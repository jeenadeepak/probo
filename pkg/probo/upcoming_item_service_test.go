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
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/validator"
)

func upcomingItem(itemType UpcomingItemType, date time.Time, title string) *UpcomingItem {
	return &UpcomingItem{
		Type:     itemType,
		Date:     date,
		Title:    title,
		RecordID: gid.New(gid.NewTenantID(), coredata.TaskEntityType),
	}
}

func upcomingItemTitles(items []*UpcomingItem) []string {
	titles := make([]string, 0, len(items))
	for _, item := range items {
		titles = append(titles, item.Title)
	}

	return titles
}

func TestUpcomingItemsWindowEnd(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)

	t.Run(
		"keeps the end the caller set",
		func(t *testing.T) {
			t.Parallel()

			to := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

			assert.Equal(t, to, upcomingItemsWindowEnd(nil, &to, now))
		},
	)

	t.Run(
		"ends 90 days after now without a start",
		func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, now.AddDate(0, 0, 90), upcomingItemsWindowEnd(nil, nil, now))
		},
	)

	t.Run(
		"ends 90 days after now when the start is in the past",
		func(t *testing.T) {
			t.Parallel()

			from := now.AddDate(0, -1, 0)

			assert.Equal(t, now.AddDate(0, 0, 90), upcomingItemsWindowEnd(&from, nil, now))
		},
	)

	t.Run(
		"ends 90 days after a future start",
		func(t *testing.T) {
			t.Parallel()

			from := now.AddDate(0, 6, 0)

			assert.Equal(t, from.AddDate(0, 0, 90), upcomingItemsWindowEnd(&from, nil, now))
		},
	)
}

func TestUpcomingItemTypesToLoad(t *testing.T) {
	t.Parallel()

	visible := []UpcomingItemType{
		UpcomingItemTypeDocumentSignature,
		UpcomingItemTypeFindingDue,
		UpcomingItemTypeTaskDeadline,
	}

	t.Run(
		"loads every visible type when none is requested",
		func(t *testing.T) {
			t.Parallel()

			assert.Equal(
				t,
				[]UpcomingItemType{
					UpcomingItemTypeTaskDeadline,
					UpcomingItemTypeFindingDue,
					UpcomingItemTypeDocumentSignature,
				},
				upcomingItemTypesToLoad(nil, visible),
			)
		},
	)

	t.Run(
		"drops requested types the caller cannot see",
		func(t *testing.T) {
			t.Parallel()

			assert.Equal(
				t,
				[]UpcomingItemType{UpcomingItemTypeFindingDue},
				upcomingItemTypesToLoad(
					[]UpcomingItemType{
						UpcomingItemTypeFindingDue,
						UpcomingItemTypeObligationDue,
					},
					visible,
				),
			)
		},
	)

	t.Run(
		"loads nothing when nothing is visible",
		func(t *testing.T) {
			t.Parallel()

			assert.Empty(t, upcomingItemTypesToLoad(nil, nil))
		},
	)
}

func TestNewUpcomingItems(t *testing.T) {
	t.Parallel()

	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)

	t.Run(
		"puts requests waiting for a decision first, then sorts by date",
		func(t *testing.T) {
			t.Parallel()

			items := newUpcomingItems(
				[]*UpcomingItem{
					upcomingItem(UpcomingItemTypeTaskDeadline, day.AddDate(0, 0, 2), "Rotate keys"),
					upcomingItem(UpcomingItemTypeDocumentSignature, day.AddDate(0, 0, 5), "Acceptable use policy"),
					upcomingItem(UpcomingItemTypeFindingDue, day.AddDate(0, 0, -3), "Missing MFA"),
					upcomingItem(UpcomingItemTypeDocumentApproval, day, "Access control policy"),
				},
			)

			assert.False(t, items.Capped)
			assert.Equal(
				t,
				[]string{
					"Access control policy",
					"Acceptable use policy",
					"Missing MFA",
					"Rotate keys",
				},
				upcomingItemTitles(items.Items),
			)
		},
	)

	t.Run(
		"breaks date ties by type then title",
		func(t *testing.T) {
			t.Parallel()

			items := newUpcomingItems(
				[]*UpcomingItem{
					upcomingItem(UpcomingItemTypeAiSystemReview, day, "Support assistant"),
					upcomingItem(UpcomingItemTypeTaskDeadline, day, "Review vendors"),
					upcomingItem(UpcomingItemTypeTaskDeadline, day, "Patch servers"),
				},
			)

			assert.Equal(
				t,
				[]string{
					"Patch servers",
					"Review vendors",
					"Support assistant",
				},
				upcomingItemTitles(items.Items),
			)
		},
	)

	t.Run(
		"cuts the list at the cap and flags it",
		func(t *testing.T) {
			t.Parallel()

			loaded := make([]*UpcomingItem, 0, UpcomingItemsMaxCount+1)
			for i := range UpcomingItemsMaxCount + 1 {
				loaded = append(loaded, upcomingItem(UpcomingItemTypeTaskDeadline, day.Add(time.Duration(i)*time.Hour), "Task"))
			}

			items := newUpcomingItems(loaded)

			require.Len(t, items.Items, UpcomingItemsMaxCount)
			assert.True(t, items.Capped)
			assert.Equal(t, day, items.Items[0].Date)
		},
	)

	t.Run(
		"returns an empty list without items",
		func(t *testing.T) {
			t.Parallel()

			items := newUpcomingItems(nil)

			assert.NotNil(t, items.Items)
			assert.Empty(t, items.Items)
			assert.False(t, items.Capped)
		},
	)
}

func TestObligationTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		obligation *coredata.Obligation
		want       string
	}{
		{
			name: "uses the area",
			obligation: &coredata.Obligation{
				Area:        new("Data protection"),
				Source:      new("GDPR"),
				Requirement: new("Keep a record of processing activities"),
			},
			want: "Data protection",
		},
		{
			name: "falls back to the source",
			obligation: &coredata.Obligation{
				Area:   new("  "),
				Source: new("GDPR"),
			},
			want: "GDPR",
		},
		{
			name: "falls back to the first line of the requirement",
			obligation: &coredata.Obligation{
				Requirement: new("Keep a record of processing activities\nReview it every year"),
			},
			want: "Keep a record of processing activities",
		},
		{
			name:       "is empty without text",
			obligation: &coredata.Obligation{},
			want:       "",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.want, obligationTitle(tt.obligation))
			},
		)
	}
}

func TestListUpcomingItemsRequest_Validate(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)
	profileID := gid.New(tenantID, coredata.MembershipProfileEntityType)
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		request ListUpcomingItemsRequest
		field   string
	}{
		{
			name: "accepts a window",
			request: ListUpcomingItemsRequest{
				OrganizationID: organizationID,
				AssigneeID:     profileID,
				Types:          []UpcomingItemType{UpcomingItemTypeTaskDeadline},
				From:           &from,
				To:             new(from.AddDate(0, 1, 0)),
			},
		},
		{
			name: "rejects an end before the start",
			request: ListUpcomingItemsRequest{
				OrganizationID: organizationID,
				AssigneeID:     profileID,
				From:           &from,
				To:             new(from.AddDate(0, 0, -1)),
			},
			field: "to",
		},
		{
			name: "rejects an assignee that is not a profile",
			request: ListUpcomingItemsRequest{
				OrganizationID: organizationID,
				AssigneeID:     gid.New(tenantID, coredata.TaskEntityType),
			},
			field: "assignee_id",
		},
		{
			name: "rejects an unknown type",
			request: ListUpcomingItemsRequest{
				OrganizationID: organizationID,
				AssigneeID:     profileID,
				Types:          []UpcomingItemType{"BIRTHDAY"},
			},
			field: "types[0]",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				err := tt.request.Validate()
				if tt.field == "" {
					assert.NoError(t, err)

					return
				}

				validationErrors, ok := err.(validator.ValidationErrors)
				require.True(t, ok, "expected validation errors, got %v", err)
				assert.NotEmpty(t, validationErrors.ByField(tt.field))
			},
		)
	}
}

func TestUpcomingItemType_UnmarshalText(t *testing.T) {
	t.Parallel()

	var itemType UpcomingItemType

	require.NoError(t, itemType.UnmarshalText([]byte("FINDING_DUE")))
	assert.Equal(t, UpcomingItemTypeFindingDue, itemType)
	assert.Error(t, itemType.UnmarshalText([]byte("BIRTHDAY")))
	assert.True(t, UpcomingItemTypeDocumentApproval.IsWaitingForDecision())
	assert.False(t, UpcomingItemTypeTaskDeadline.IsWaitingForDecision())
}
