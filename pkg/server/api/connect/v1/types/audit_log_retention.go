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
	"go.probo.inc/probo/pkg/iam"
)

func NewAuditLogRetention(retention *iam.AuditLogRetention) *AuditLogRetention {
	policy := retention.Policy

	var updatedBy *Profile
	if retention.UpdatedByProfileID != nil {
		updatedBy = &Profile{ID: *retention.UpdatedByProfileID}
	}

	var lastPurge *AuditLogPurge
	if retention.LastPurge != nil {
		lastPurge = &AuditLogPurge{
			EntryID:      retention.LastPurge.EntryID,
			RanAt:        retention.LastPurge.RanAt,
			Cutoff:       retention.LastPurge.Cutoff,
			DeletedCount: int(retention.LastPurge.DeletedCount),
		}
	}

	return &AuditLogRetention{
		Mode:                       retention.Mode,
		RetentionDays:              retention.RetentionDays,
		EffectiveRetentionDays:     retention.EffectiveRetentionDays(),
		ServerDefaultRetentionDays: policy.DefaultRetentionDays(),
		MaxRetentionDays:           policy.MaxRetentionDays(),
		MinRetentionDays:           iam.MinAuditLogRetentionDays,
		MaxSelectableRetentionDays: policy.MaxSelectableRetentionDays(),
		Cutoff:                     retention.Cutoff,
		ExpiredEntryCount:          retention.ExpiredEntryCount,
		LastPurge:                  lastPurge,
		UpdatedAt:                  retention.UpdatedAt,
		UpdatedBy:                  updatedBy,
	}
}

func NewAuditLogRetentionPreview(preview *iam.AuditLogRetentionPreview) *AuditLogRetentionPreview {
	return &AuditLogRetentionPreview{
		EffectiveRetentionDays: preview.EffectiveRetentionDays(),
		Cutoff:                 preview.Cutoff,
		EntryCount:             preview.EntryCount,
	}
}
