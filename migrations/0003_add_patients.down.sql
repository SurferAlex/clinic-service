ALTER TABLE tasks
	DROP CONSTRAINT IF EXISTS fk_tasks_patient_id,
	DROP COLUMN IF EXISTS patient_id;

ALTER TABLE task_templates
	DROP CONSTRAINT IF EXISTS fk_task_templates_patient_id,
	DROP COLUMN IF EXISTS patient_id;

DROP TABLE IF EXISTS patients;
