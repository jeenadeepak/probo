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

-- How long an organization keeps its audit log entries. An organization
-- without a row follows the server setting, which is how every
-- organization behaved before this table existed.

CREATE TYPE audit_log_retention_mode AS ENUM (
    'SERVER_DEFAULT',
    'KEEP_ALL',
    'DELETE_AFTER'
);

CREATE TABLE audit_log_retention_settings (
    organization_id TEXT PRIMARY KEY REFERENCES organizations(id)
        ON UPDATE CASCADE ON DELETE CASCADE,
    tenant_id TEXT NOT NULL,
    mode audit_log_retention_mode NOT NULL,
    retention_days INTEGER,
    updated_by_profile_id TEXT REFERENCES iam_membership_profiles(id)
        ON UPDATE CASCADE ON DELETE SET NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL,
    CONSTRAINT audit_log_retention_settings_retention_days_check CHECK (
        (mode = 'DELETE_AFTER' AND retention_days > 0)
        OR (mode <> 'DELETE_AFTER' AND retention_days IS NULL)
    )
);
