CREATE UNIQUE INDEX idx_sprints_one_active_per_project
ON sprints (project_id)
WHERE status = 'active';
