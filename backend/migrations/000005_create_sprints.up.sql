CREATE TABLE IF NOT EXISTS sprints (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    goal       TEXT,
    start_date DATE,
    end_date   DATE,
    status     TEXT NOT NULL DEFAULT 'planned'
                   CHECK (status IN ('planned', 'active', 'completed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_sprints_project ON sprints(project_id);
CREATE INDEX IF NOT EXISTS idx_sprints_status  ON sprints(status);

-- Now that sprints exists, add the foreign key constraint we deferred on issues
ALTER TABLE issues
    ADD CONSTRAINT fk_issues_sprint
    FOREIGN KEY (sprint_id)
    REFERENCES sprints(id)
    ON DELETE SET NULL;
