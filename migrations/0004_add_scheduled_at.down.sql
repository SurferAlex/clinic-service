DROP INDEX IF EXISTS idx_tasks_scheduled_at;

ALTER TABLE tasks
	DROP COLUMN IF EXISTS scheduled_at;
