ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS scheduled_at TIMESTAMPTZ NULL;

UPDATE tasks
SET scheduled_at = (scheduled_for::timestamp AT TIME ZONE 'UTC')
WHERE scheduled_at IS NULL
  AND scheduled_for IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_tasks_scheduled_at ON tasks (scheduled_at);
