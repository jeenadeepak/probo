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

type (
	DocumentVersionComparison struct {
		PropertyChanges   []*DocumentVersionPropertyChange
		Blocks            []*DocumentVersionComparisonBlock
		ChangedBlockCount int

		// Base and Compared back the baseVersion and version fields, whose
		// resolvers check that the viewer can read each version.
		Base     *coredata.DocumentVersion
		Compared *coredata.DocumentVersion
	}
)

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
		PropertyChanges:   propertyChanges,
		Blocks:            blocks,
		ChangedBlockCount: comparison.ChangedBlockCount,
		Base:              comparison.BaseVersion,
		Compared:          comparison.Version,
	}
}
