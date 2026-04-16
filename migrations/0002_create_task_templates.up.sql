CREATE TABLE IF NOT EXISTS task_templates (
	id BIGSERIAL PRIMARY KEY,
	title TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	recurrence_type TEXT NOT NULL,
	config JSONB NOT NULL DEFAULT '{}'::jsonb,
	active BOOLEAN NOT NULL DEFAULT TRUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS template_id BIGINT NULL REFERENCES task_templates(id) ON DELETE SET NULL,
	ADD COLUMN IF NOT EXISTS scheduled_for DATE NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_tasks_template_id_scheduled_for
	ON tasks (template_id, scheduled_for)
	WHERE template_id IS NOT NULL;
