-- Copyright (c) 2026 Probo Inc <hello@probo.com>.
--
-- Permission is hereby granted, free of charge, to any person obtaining a copy
-- of this software and associated documentation files (the "Software"), to deal
-- in the Software without restriction, including without limitation the rights
-- to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
-- copies of the Software, and to permit persons to whom the Software is
-- furnished to do so, subject to the following conditions:
--
-- The above copyright notice and this permission notice shall be included in
-- all copies or substantial portions of the Software.
--
-- THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
-- IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
-- FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
-- AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
-- LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
-- OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
-- SOFTWARE.

-- An organization without a row uses the defaults: every rule off and a
-- minimum of one approver.
CREATE TABLE document_approval_settings (
    organization_id TEXT PRIMARY KEY REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    tenant_id TEXT NOT NULL,
    block_self_approval BOOLEAN NOT NULL,
    require_approval BOOLEAN NOT NULL,
    minimum_approvers INTEGER NOT NULL
        CHECK (minimum_approvers BETWEEN 1 AND 100),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- Existing versions and quorums keep NULL: who published or requested
-- them was not recorded.
ALTER TABLE document_versions
    ADD COLUMN published_by_profile_id TEXT REFERENCES iam_membership_profiles(id)
        ON UPDATE CASCADE ON DELETE SET NULL;

ALTER TABLE document_version_approval_quorums
    ADD COLUMN requested_by_profile_id TEXT REFERENCES iam_membership_profiles(id)
        ON UPDATE CASCADE ON DELETE SET NULL;
