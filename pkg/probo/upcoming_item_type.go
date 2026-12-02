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
	"encoding"
	"fmt"
	"slices"
)

type (
	// UpcomingItemType is the kind of dated item a member has to act on.
	UpcomingItemType string
)

const (
	UpcomingItemTypeTaskDeadline             UpcomingItemType = "TASK_DEADLINE"
	UpcomingItemTypeEvidenceDue              UpcomingItemType = "EVIDENCE_DUE"
	UpcomingItemTypeControlTestDue           UpcomingItemType = "CONTROL_TEST_DUE"
	UpcomingItemTypeObligationDue            UpcomingItemType = "OBLIGATION_DUE"
	UpcomingItemTypeFindingDue               UpcomingItemType = "FINDING_DUE"
	UpcomingItemTypeProcessingActivityReview UpcomingItemType = "PROCESSING_ACTIVITY_REVIEW"
	UpcomingItemTypeAiSystemReview           UpcomingItemType = "AI_SYSTEM_REVIEW"
	UpcomingItemTypeDocumentApproval         UpcomingItemType = "DOCUMENT_APPROVAL"
	UpcomingItemTypeDocumentSignature        UpcomingItemType = "DOCUMENT_SIGNATURE"
)

var (
	_ fmt.Stringer             = UpcomingItemType("")
	_ encoding.TextMarshaler   = UpcomingItemType("")
	_ encoding.TextUnmarshaler = (*UpcomingItemType)(nil)
)

func UpcomingItemTypes() []UpcomingItemType {
	return []UpcomingItemType{
		UpcomingItemTypeTaskDeadline,
		UpcomingItemTypeEvidenceDue,
		UpcomingItemTypeControlTestDue,
		UpcomingItemTypeObligationDue,
		UpcomingItemTypeFindingDue,
		UpcomingItemTypeProcessingActivityReview,
		UpcomingItemTypeAiSystemReview,
		UpcomingItemTypeDocumentApproval,
		UpcomingItemTypeDocumentSignature,
	}
}

// IsWaitingForDecision reports whether the item is a request waiting for the
// member's decision rather than a due date.
func (v UpcomingItemType) IsWaitingForDecision() bool {
	switch v {
	case UpcomingItemTypeDocumentApproval, UpcomingItemTypeDocumentSignature:
		return true
	default:
		return false
	}
}

func (v UpcomingItemType) IsValid() bool {
	return slices.Contains(UpcomingItemTypes(), v)
}

func (v UpcomingItemType) String() string {
	return string(v)
}

func (v UpcomingItemType) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *UpcomingItemType) UnmarshalText(text []byte) error {
	val := UpcomingItemType(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid UpcomingItemType value: %q", string(text))
	}

	*v = val

	return nil
}
