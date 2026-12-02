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

package types

import (
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/probo"
)

func NewComparedDocumentVersion(dv *coredata.DocumentVersion) *ComparedDocumentVersion {
	return &ComparedDocumentVersion{
		ID:          dv.ID,
		DocumentID:  dv.DocumentID,
		Title:       dv.Title,
		Major:       dv.Major,
		Minor:       dv.Minor,
		Status:      dv.Status,
		Changelog:   dv.Changelog,
		PublishedAt: dv.PublishedAt,
		CreatedAt:   dv.CreatedAt,
	}
}

func NewDocumentVersionComparison(comparison *probo.DocumentVersionComparison) *DocumentVersionComparison {
	propertyChanges := make([]*DocumentVersionPropertyChange, len(comparison.PropertyChanges))
	for i, change := range comparison.PropertyChanges {
		propertyChanges[i] = &DocumentVersionPropertyChange{
			Property: change.Property,
			OldValue: change.OldValue,
			NewValue: change.NewValue,
		}
	}

	blocks := make([]*DocumentVersionComparisonBlock, len(comparison.Blocks))
	for i, block := range comparison.Blocks {
		segments := make([]*DocumentVersionTextSegment, len(block.Segments))
		for j, segment := range block.Segments {
			segments[j] = &DocumentVersionTextSegment{
				Change: segment.Change,
				Text:   segment.Text,
			}
		}

		var headingLevel *int
		if block.HeadingLevel > 0 {
			headingLevel = new(block.HeadingLevel)
		}

		blocks[i] = &DocumentVersionComparisonBlock{
			Change:       block.Change,
			BlockType:    block.Type,
			HeadingLevel: headingLevel,
			Segments:     segments,
		}
	}

	return &DocumentVersionComparison{
		BaseVersion:       NewComparedDocumentVersion(comparison.BaseVersion),
		Version:           NewComparedDocumentVersion(comparison.Version),
		PropertyChanges:   propertyChanges,
		Blocks:            blocks,
		ChangedBlockCount: comparison.ChangedBlockCount,
	}
}

func NewCompareDocumentVersionsOutput(comparison *probo.DocumentVersionComparison) CompareDocumentVersionsOutput {
	if comparison == nil {
		return CompareDocumentVersionsOutput{}
	}

	return CompareDocumentVersionsOutput{
		Comparison: NewDocumentVersionComparison(comparison),
	}
}
