WITH ranked AS (
	SELECT
		id,
		ROW_NUMBER() OVER (PARTITION BY patient_id, scheduled_at ORDER BY id) AS rn
	FROM tasks
	WHERE scheduled_at IS NOT NULL
)
DELETE FROM tasks t
USING ranked r
WHERE t.id = r.id
  AND r.rn > 1;

CREATE UNIQUE INDEX IF NOT EXISTS uq_tasks_patient_id_scheduled_at
	ON tasks (patient_id, scheduled_at)
	WHERE scheduled_at IS NOT NULL;

