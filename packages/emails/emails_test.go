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

package emails_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.probo.inc/probo/packages/emails"
)

func collapseSpaces(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func TestPresenter_RenderDocumentApproval(t *testing.T) {
	t.Parallel()

	presenter := emails.NewPresenter("https://probo.example.com", "Jane Doe")

	subject, textBody, htmlBody, err := presenter.RenderDocumentApproval(
		context.Background(),
		"https://probo.example.com/approvals",
		"Example Org",
		[]emails.DocumentSummary{
			{
				Title:           "Access Control Policy",
				Type:            "Policy",
				URL:             "https://probo.example.com/approvals/access-control",
				Version:         "2.0",
				Changelog:       "Access is reviewed every month.\nLogs are kept for two <years>.",
				BaseVersion:     "1.0",
				ChangedSections: 3,
			},
			{
				Title:           "Backup Policy",
				Type:            "Policy",
				URL:             "https://probo.example.com/approvals/backup",
				Version:         "1.1",
				BaseVersion:     "1.0",
				ChangedSections: 1,
			},
			{
				Title:     "Incident Response Plan",
				Type:      "Plan",
				URL:       "https://probo.example.com/approvals/incident-response",
				Version:   "1.0",
				Changelog: "First version.",
			},
			{
				Title: "Vendor Management Procedure",
				Type:  "Procedure",
				URL:   "https://probo.example.com/approvals/vendor-management",
			},
		},
		"https://probo.example.com/settings",
	)
	require.NoError(t, err)
	require.NotNil(t, htmlBody)

	assert.Equal(t, "Action Required – Please review and approve Example Org compliance documents", subject)

	assert.Contains(
		t,
		textBody,
		"- Access Control Policy (Policy), version 2.0: https://probo.example.com/approvals/access-control\n"+
			"  3 sections changed since version 1.0\n"+
			"  Changelog: Access is reviewed every month.\nLogs are kept for two <years>.\n",
	)
	assert.Contains(
		t,
		textBody,
		"- Backup Policy (Policy), version 1.1: https://probo.example.com/approvals/backup\n"+
			"  1 section changed since version 1.0\n",
	)
	assert.Contains(
		t,
		textBody,
		"- Incident Response Plan (Plan), version 1.0: https://probo.example.com/approvals/incident-response\n"+
			"  Changelog: First version.\n",
	)
	assert.Contains(
		t,
		textBody,
		"- Vendor Management Procedure (Procedure): https://probo.example.com/approvals/vendor-management\n",
	)

	html := collapseSpaces(*htmlBody)

	assert.Contains(t, html, "Access Control Policy</a> (Policy), version 2.0")
	assert.Contains(t, html, "3 sections changed since version 1.0")
	assert.Contains(t, html, "Changelog: Access is reviewed every month.<br />Logs are kept for two &lt;years&gt;.")
	assert.Contains(t, html, "1 section changed since version 1.0")
	assert.Contains(t, html, "Incident Response Plan</a> (Plan), version 1.0")
	assert.Contains(t, html, "Vendor Management Procedure</a> (Procedure) </li>")
	assert.NotContains(t, html, "<years>")
}
