CREATE TABLE IF NOT EXISTS patients (
	id BIGSERIAL PRIMARY KEY,
	full_name TEXT NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO patients (id, full_name, created_at, updated_at)
VALUES (1, 'Default patient', NOW(), NOW())
ON CONFLICT (id) DO NOTHING;

SELECT setval(pg_get_serial_sequence('patients', 'id'), (SELECT GREATEST(COALESCE(MAX(id), 1), 1) FROM patients));

ALTER TABLE task_templates
	ADD COLUMN IF NOT EXISTS patient_id BIGINT NULL;

UPDATE task_templates
SET patient_id = 1
WHERE patient_id IS NULL;

ALTER TABLE task_templates
	ALTER COLUMN patient_id SET NOT NULL,
	ADD CONSTRAINT fk_task_templates_patient_id
		FOREIGN KEY (patient_id) REFERENCES patients(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_task_templates_patient_id ON task_templates (patient_id);

ALTER TABLE tasks
	ADD COLUMN IF NOT EXISTS patient_id BIGINT NULL;

UPDATE tasks
SET patient_id = 1
WHERE patient_id IS NULL;

ALTER TABLE tasks
	ALTER COLUMN patient_id SET NOT NULL,
	ADD CONSTRAINT fk_tasks_patient_id
		FOREIGN KEY (patient_id) REFERENCES patients(id) ON DELETE CASCADE;

CREATE INDEX IF NOT EXISTS idx_tasks_patient_id ON tasks (patient_id);
