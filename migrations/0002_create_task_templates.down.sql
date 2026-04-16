DROP INDEX IF EXISTS uq_tasks_template_id_scheduled_for;

ALTER TABLE tasks
	DROP COLUMN IF EXISTS scheduled_for,
	DROP COLUMN IF EXISTS template_id;

DROP TABLE IF EXISTS task_templates;
