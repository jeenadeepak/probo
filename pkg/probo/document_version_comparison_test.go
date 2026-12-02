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

package probo_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/richtext"
)

func comparedVersion(title string, documentType coredata.DocumentType, classification coredata.DocumentClassification, text string) *coredata.DocumentVersion {
	content, err := richtext.FromPlainText(text)
	if err != nil {
		panic(err)
	}

	return &coredata.DocumentVersion{
		Title:          title,
		DocumentType:   documentType,
		Classification: classification,
		Content:        content,
	}
}

func TestCompareDocumentVersions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                string
		base                *coredata.DocumentVersion
		version             *coredata.DocumentVersion
		wantPropertyChanges []probo.DocumentVersionPropertyChange
		wantChangedBlocks   int
	}{
		{
			name: "same properties and content",
			base: comparedVersion(
				"Access Control Policy",
				coredata.DocumentTypePolicy,
				coredata.DocumentClassificationInternal,
				"Scope\nAccess is reviewed every quarter.",
			),
			version: comparedVersion(
				"Access Control Policy",
				coredata.DocumentTypePolicy,
				coredata.DocumentClassificationInternal,
				"Scope\nAccess is reviewed every quarter.",
			),
			wantPropertyChanges: []probo.DocumentVersionPropertyChange{},
		},
		{
			name: "every property and one block changed",
			base: comparedVersion(
				"Access Control Policy",
				coredata.DocumentTypePolicy,
				coredata.DocumentClassificationInternal,
				"Scope\nAccess is reviewed every quarter.",
			),
			version: comparedVersion(
				"Access Management Procedure",
				coredata.DocumentTypeProcedure,
				coredata.DocumentClassificationConfidential,
				"Scope\nAccess is reviewed every month.",
			),
			wantPropertyChanges: []probo.DocumentVersionPropertyChange{
				{
					Property: probo.DocumentVersionPropertyTitle,
					OldValue: "Access Control Policy",
					NewValue: "Access Management Procedure",
				},
				{
					Property: probo.DocumentVersionPropertyDocumentType,
					OldValue: "POLICY",
					NewValue: "PROCEDURE",
				},
				{
					Property: probo.DocumentVersionPropertyClassification,
					OldValue: "INTERNAL",
					NewValue: "CONFIDENTIAL",
				},
			},
			wantChangedBlocks: 1,
		},
		{
			name: "classification change only",
			base: comparedVersion(
				"Access Control Policy",
				coredata.DocumentTypePolicy,
				coredata.DocumentClassificationInternal,
				"Scope",
			),
			version: comparedVersion(
				"Access Control Policy",
				coredata.DocumentTypePolicy,
				coredata.DocumentClassificationSecret,
				"Scope",
			),
			wantPropertyChanges: []probo.DocumentVersionPropertyChange{
				{
					Property: probo.DocumentVersionPropertyClassification,
					OldValue: "INTERNAL",
					NewValue: "SECRET",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				comparison, err := probo.CompareDocumentVersions(tt.base, tt.version)
				require.NoError(t, err)

				assert.Same(t, tt.base, comparison.BaseVersion)
				assert.Same(t, tt.version, comparison.Version)
				assert.Equal(t, tt.wantPropertyChanges, comparison.PropertyChanges)
				assert.Equal(t, tt.wantChangedBlocks, comparison.ChangedBlockCount)
			},
		)
	}
}

func TestCompareDocumentVersions_InvalidContent(t *testing.T) {
	t.Parallel()

	base := comparedVersion("Access Control Policy", coredata.DocumentTypePolicy, coredata.DocumentClassificationInternal, "Scope")
	version := comparedVersion("Access Control Policy", coredata.DocumentTypePolicy, coredata.DocumentClassificationInternal, "Scope")
	version.Content = "{"

	_, err := probo.CompareDocumentVersions(base, version)
	require.Error(t, err)
}
