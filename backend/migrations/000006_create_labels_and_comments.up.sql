-- Labels table (workspace-scoped)
CREATE TABLE IF NOT EXISTS labels (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_id UUID NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    color        TEXT NOT NULL DEFAULT '#6366f1',
    UNIQUE (workspace_id, name)
);

CREATE INDEX IF NOT EXISTS idx_labels_workspace ON labels(workspace_id);

-- Issue labels join table
CREATE TABLE IF NOT EXISTS issue_labels (
    issue_id  UUID NOT NULL REFERENCES issues(id)  ON DELETE CASCADE,
    label_id  UUID NOT NULL REFERENCES labels(id)  ON DELETE CASCADE,
    PRIMARY KEY (issue_id, label_id)
);

CREATE INDEX IF NOT EXISTS idx_issue_labels_issue  ON issue_labels(issue_id);
CREATE INDEX IF NOT EXISTS idx_issue_labels_label  ON issue_labels(label_id);

-- Comments table
CREATE TABLE IF NOT EXISTS comments (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    issue_id   UUID NOT NULL REFERENCES issues(id)  ON DELETE CASCADE,
    author_id  UUID REFERENCES users(id) ON DELETE SET NULL,
    body       TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_comments_issue ON comments(issue_id);
