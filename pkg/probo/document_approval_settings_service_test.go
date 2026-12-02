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
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/gid"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/validator"
)

func TestUpdateDocumentApprovalSettingsRequest_Validate(t *testing.T) {
	t.Parallel()

	tenantID := gid.NewTenantID()
	organizationID := gid.New(tenantID, coredata.OrganizationEntityType)

	tests := []struct {
		name      string
		req       probo.UpdateDocumentApprovalSettingsRequest
		wantField string
	}{
		{
			name: "every setting omitted",
			req: probo.UpdateDocumentApprovalSettingsRequest{
				OrganizationID: organizationID,
			},
		},
		{
			name: "every setting given",
			req: probo.UpdateDocumentApprovalSettingsRequest{
				OrganizationID:    organizationID,
				BlockSelfApproval: new(true),
				RequireApproval:   new(false),
				MinimumApprovers:  new(3),
			},
		},
		{
			name: "minimum approvers at the lower bound",
			req: probo.UpdateDocumentApprovalSettingsRequest{
				OrganizationID:   organizationID,
				MinimumApprovers: new(1),
			},
		},
		{
			name: "minimum approvers at the upper bound",
			req: probo.UpdateDocumentApprovalSettingsRequest{
				OrganizationID:   organizationID,
				MinimumApprovers: new(100),
			},
		},
		{
			name: "minimum approvers below the lower bound",
			req: probo.UpdateDocumentApprovalSettingsRequest{
				OrganizationID:   organizationID,
				MinimumApprovers: new(0),
			},
			wantField: "minimum_approvers",
		},
		{
			name: "minimum approvers above the upper bound",
			req: probo.UpdateDocumentApprovalSettingsRequest{
				OrganizationID:   organizationID,
				MinimumApprovers: new(101),
			},
			wantField: "minimum_approvers",
		},
		{
			name: "organization id of another entity type",
			req: probo.UpdateDocumentApprovalSettingsRequest{
				OrganizationID: gid.New(tenantID, coredata.DocumentEntityType),
			},
			wantField: "organization_id",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				err := tt.req.Validate()

				if tt.wantField == "" {
					assert.NoError(t, err)

					return
				}

				validationErrors, ok := errors.AsType[validator.ValidationErrors](err)
				require.True(t, ok, "expected validation errors, got %v", err)
				assert.Equal(t, []string{tt.wantField}, validationErrors.Fields())
			},
		)
	}
}

func TestDocumentApprovalRuleErrors_Error(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "approval required",
			err:  &probo.ErrApprovalRequired{},
			want: "approval is required: publish with approvers",
		},
		{
			name: "one approver required",
			err:  &probo.ErrNotEnoughApprovers{Minimum: 1},
			want: "at least 1 approver is required",
		},
		{
			name: "several approvers required",
			err:  &probo.ErrNotEnoughApprovers{Minimum: 3},
			want: "at least 3 approvers are required",
		},
		{
			name: "self-approval not allowed",
			err:  &probo.ErrSelfApprovalNotAllowed{},
			want: "self-approval is not allowed: the member who requests approval cannot approve",
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name,
			func(t *testing.T) {
				t.Parallel()

				assert.Equal(t, tt.want, tt.err.Error())
			},
		)
	}
}
