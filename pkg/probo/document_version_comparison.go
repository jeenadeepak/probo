// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package probo

import (
	"context"
	"errors"
	"fmt"

	"go.gearno.de/kit/pg"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/richtext"
	"go.probo.inc/probo/pkg/validator"
)

type (
	// DocumentVersionProperty is a document property a comparison reports
	// when it differs between two versions.
	DocumentVersionProperty string

	DocumentVersionPropertyChange struct {
		Property DocumentVersionProperty
		OldValue string
		NewValue string
	}

	// DocumentVersionComparison compares Version with BaseVersion, an
	// earlier version of the same document by default.
	DocumentVersionComparison struct {
		BaseVersion       *coredata.DocumentVersion
		Version           *coredata.DocumentVersion
		PropertyChanges   []DocumentVersionPropertyChange
		Blocks            []richtext.ComparedBlock
		ChangedBlockCount int
	}
)

const (
	DocumentVersionPropertyTitle          DocumentVersionProperty = "TITLE"
	DocumentVersionPropertyDocumentType   DocumentVersionProperty = "DOCUMENT_TYPE"
	DocumentVersionPropertyClassification DocumentVersionProperty = "CLASSIFICATION"
)

// CompareDocumentVersions compares the properties and the content of version
// with those of base.
func CompareDocumentVersions(
	base *coredata.DocumentVersion,
	version *coredata.DocumentVersion,
) (*DocumentVersionComparison, error) {
	content, err := richtext.CompareContent(base.Content, version.Content)
	if err != nil {
		return nil, fmt.Errorf("cannot compare document version content: %w", err)
	}

	comparison := &DocumentVersionComparison{
		BaseVersion:       base,
		Version:           version,
		PropertyChanges:   []DocumentVersionPropertyChange{},
		Blocks:            content.Blocks,
		ChangedBlockCount: content.ChangedBlockCount,
	}

	properties := []DocumentVersionPropertyChange{
		{
			Property: DocumentVersionPropertyTitle,
			OldValue: base.Title,
			NewValue: version.Title,
		},
		{
			Property: DocumentVersionPropertyDocumentType,
			OldValue: base.DocumentType.String(),
			NewValue: version.DocumentType.String(),
		},
		{
			Property: DocumentVersionPropertyClassification,
			OldValue: base.Classification.String(),
			NewValue: version.Classification.String(),
		},
	}

	for _, property := range properties {
		if property.OldValue != property.NewValue {
			comparison.PropertyChanges = append(comparison.PropertyChanges, property)
		}
	}

	return comparison, nil
}

// GetComparisonBase returns the version a document version is compared with
// by default: the most recent earlier version of the same document that was
// approved, or else the most recent earlier published version. It returns
// nil when the document has neither.
func (s *DocumentService) GetComparisonBase(
	ctx context.Context,
	scope coredata.Scoper,
	documentVersionID gid.GID,
) (*coredata.DocumentVersion, error) {
	var base *coredata.DocumentVersion

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			version := &coredata.DocumentVersion{}
			if err := version.LoadByID(ctx, conn, scope, documentVersionID); err != nil {
				return fmt.Errorf("cannot load document version: %w", err)
			}

			candidate := &coredata.DocumentVersion{}
			if err := candidate.LoadComparisonBase(ctx, conn, scope, version); err != nil {
				if errors.Is(err, coredata.ErrResourceNotFound) {
					return nil
				}

				return fmt.Errorf("cannot load comparison base: %w", err)
			}

			base = candidate

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return base, nil
}

// CompareVersions compares a document version with baseVersionID, or with
// its comparison base when baseVersionID is nil. It returns nil when no base
// is given and the version has none. Both versions must belong to the same
// document.
func (s *DocumentService) CompareVersions(
	ctx context.Context,
	scope coredata.Scoper,
	documentVersionID gid.GID,
	baseVersionID *gid.GID,
) (*DocumentVersionComparison, error) {
	v := validator.New()
	v.Check(
		documentVersionID,
		"document_version_id",
		validator.Required(),
		validator.GID(coredata.DocumentVersionEntityType),
	)
	v.Check(baseVersionID, "base_version_id", validator.GID(coredata.DocumentVersionEntityType))

	if err := v.Error(); err != nil {
		return nil, err
	}

	var comparison *DocumentVersionComparison

	err := s.svc.pg.WithConn(
		ctx,
		func(ctx context.Context, conn pg.Querier) error {
			version := &coredata.DocumentVersion{}
			if err := version.LoadByID(ctx, conn, scope, documentVersionID); err != nil {
				return fmt.Errorf("cannot load document version: %w", err)
			}

			base := &coredata.DocumentVersion{}

			if baseVersionID == nil {
				if err := base.LoadComparisonBase(ctx, conn, scope, version); err != nil {
					if errors.Is(err, coredata.ErrResourceNotFound) {
						return nil
					}

					return fmt.Errorf("cannot load comparison base: %w", err)
				}
			} else {
				if err := base.LoadByID(ctx, conn, scope, *baseVersionID); err != nil {
					return fmt.Errorf("cannot load base document version: %w", err)
				}

				if base.DocumentID != version.DocumentID {
					return validator.ValidationErrors{
						{
							Field:   "base_version_id",
							Code:    validator.ErrorCodeCustom,
							Message: "must be a version of the same document",
							Value:   base.ID,
						},
					}
				}
			}

			result, err := CompareDocumentVersions(base, version)
			if err != nil {
				return err
			}

			comparison = result

			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return comparison, nil
}
