ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS recurrence JSONB NOT NULL DEFAULT '{"type":"none"}',
	ADD COLUMN IF NOT EXISTS is_template BOOLEAN NOT NULL DEFAULT FALSE,
	ADD COLUMN IF NOT EXISTS source_task_id BIGINT NULL REFERENCES tasks(id) ON DELETE SET NULL,
	ADD COLUMN IF NOT EXISTS scheduled_for DATE NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_is_template ON tasks (is_template);
CREATE INDEX IF NOT EXISTS idx_tasks_source_task_id ON tasks (source_task_id);
CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_for ON tasks (scheduled_for);
