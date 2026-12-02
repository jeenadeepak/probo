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

package console_v1

import (
	"context"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/probo"
	"go.probo.inc/probo/pkg/server/api/console/v1/types"
	"go.probo.inc/probo/pkg/server/gqlx"
)

// authorizeVersionApprover lets an employee read the comparison of a version
// they approve. The approvals page reads that version from the viewer's
// approvable document, the same way it reads the version itself; a version
// reached another way, such as a comparison base, stays closed.
func (r *Resolver) authorizeVersionApprover(
	ctx context.Context,
	version *types.EmployeeDocumentVersion,
) (*coredata.Scope, error) {
	scope, err := r.authorize(ctx, version.DocumentID, probo.ActionEmployeeDocumentGet)
	if err != nil {
		return nil, err
	}

	if version.FilterMode != types.EmployeeDocumentFilterModeApproval {
		return nil, gqlx.Forbiddenf(ctx, "only an approver of the document version can compare it")
	}

	return scope, nil
}
