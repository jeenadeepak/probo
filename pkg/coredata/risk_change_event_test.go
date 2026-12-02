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

package coredata

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/pkg/gid"
)

func TestDiffRiskChange_Create(t *testing.T) {
	t.Parallel()

	changeType, before, after, write, err := DiffRiskChange(nil, sampleRisk(), RiskChangeInput{})
	require.NoError(t, err)
	require.True(t, write)
	assert.Equal(t, RiskChangeTypeCreated, changeType)
	assert.Nil(t, before)
	assert.JSONEq(t, `{"name":"Data breach","category":"Security","description":"Customer data leaks"}`, string(after))
}

func TestDiffRiskChange_UnchangedFieldsWriteNothing(t *testing.T) {
	t.Parallel()

	risk := sampleRisk()
	controlID := gid.New(gid.NewTenantID(), InternalControlEntityType)

	_, _, _, write, err := DiffRiskChange(
		risk,
		risk,
		RiskChangeInput{
			InternalControls: &RiskLinkChange{
				Before: []gid.GID{controlID},
				After:  []gid.GID{controlID},
			},
		},
	)
	require.NoError(t, err)
	assert.False(t, write)
}

func TestDiffRiskChange_FieldUpdate(t *testing.T) {
	t.Parallel()

	beforeRisk := sampleRisk()
	afterRisk := *beforeRisk
	afterRisk.Description = nil
	afterRisk.Note = "Reviewed"

	changeType, before, after, write, err := DiffRiskChange(beforeRisk, &afterRisk, RiskChangeInput{})
	require.NoError(t, err)
	require.True(t, write)
	assert.Equal(t, RiskChangeTypeUpdated, changeType)
	assert.JSONEq(t, `{"description":"Customer data leaks","note":""}`, string(before))
	assert.JSONEq(t, `{"description":null,"note":"Reviewed"}`, string(after))
}

func TestDiffRiskChange_LinkSet(t *testing.T) {
	t.Parallel()

	risk := sampleRisk()
	tenantID := gid.NewTenantID()
	kept := gid.New(tenantID, DocumentEntityType)
	linked := gid.New(tenantID, DocumentEntityType)

	changeType, before, after, write, err := DiffRiskChange(
		risk,
		risk,
		RiskChangeInput{
			Documents: &RiskLinkChange{
				Before: []gid.GID{kept},
				After:  []gid.GID{linked, kept},
			},
		},
	)
	require.NoError(t, err)
	require.True(t, write)
	assert.Equal(t, RiskChangeTypeUpdated, changeType)
	assert.JSONEq(t, `{"document_ids":["`+kept.String()+`"]}`, string(before))

	expected, err := json.Marshal(map[string][]string{"document_ids": idList([]gid.GID{kept, linked})})
	require.NoError(t, err)
	assert.JSONEq(t, string(expected), string(after))
}

func TestDiffRiskChange_Delete(t *testing.T) {
	t.Parallel()

	changeType, before, after, write, err := DiffRiskChange(sampleRisk(), nil, RiskChangeInput{})
	require.NoError(t, err)
	require.True(t, write)
	assert.Equal(t, RiskChangeTypeDeleted, changeType)
	assert.Contains(t, string(before), `"name":"Data breach"`)
	assert.Nil(t, after)
}

func sampleRisk() *Risk {
	description := "Customer data leaks"

	return &Risk{
		Name:        "Data breach",
		Description: &description,
		Category:    "Security",
	}
}
