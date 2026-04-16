package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
	templatedomain "example.com/taskservice/internal/domain/template"
)

type TemplateRepository struct {
	pool *pgxpool.Pool
}

func NewTemplateRepository(pool *pgxpool.Pool) *TemplateRepository {
	return &TemplateRepository{pool: pool}
}

func (r *TemplateRepository) Create(ctx context.Context, tpl *templatedomain.Template) (*templatedomain.Template, error) {
	const query = `
		INSERT INTO task_templates (patient_id, title, description, recurrence_type, config, active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, patient_id, title, description, recurrence_type, config, active, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, tpl.PatientID, tpl.Title, tpl.Description, tpl.RecurrenceType, []byte(tpl.Config), tpl.Active, tpl.CreatedAt, tpl.UpdatedAt)
	return scanTemplate(row)
}

func (r *TemplateRepository) GetByID(ctx context.Context, id int64) (*templatedomain.Template, error) {
	const query = `
		SELECT id, patient_id, title, description, recurrence_type, config, active, created_at, updated_at
		FROM task_templates
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTemplate(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return found, nil
}

func (r *TemplateRepository) List(ctx context.Context) ([]templatedomain.Template, error) {
	const query = `
		SELECT id, patient_id, title, description, recurrence_type, config, active, created_at, updated_at
		FROM task_templates
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]templatedomain.Template, 0)
	for rows.Next() {
		tpl, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *tpl)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *TemplateRepository) ListByPatientID(ctx context.Context, patientID int64) ([]templatedomain.Template, error) {
	const query = `
		SELECT id, patient_id, title, description, recurrence_type, config, active, created_at, updated_at
		FROM task_templates
		WHERE patient_id = $1
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]templatedomain.Template, 0)
	for rows.Next() {
		tpl, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *tpl)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *TemplateRepository) Update(ctx context.Context, tpl *templatedomain.Template) (*templatedomain.Template, error) {
	const query = `
		UPDATE task_templates
		SET patient_id = $1,
			title = $2,
			description = $3,
			recurrence_type = $4,
			config = $5,
			active = $6,
			updated_at = $7
		WHERE id = $8
		RETURNING id, patient_id, title, description, recurrence_type, config, active, created_at, updated_at
	`

	row := r.pool.QueryRow(ctx, query, tpl.PatientID, tpl.Title, tpl.Description, tpl.RecurrenceType, []byte(tpl.Config), tpl.Active, tpl.UpdatedAt, tpl.ID)
	updated, err := scanTemplate(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return updated, nil
}

func (r *TemplateRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM task_templates WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}
	return nil
}

type templateScanner interface {
	Scan(dest ...any) error
}

func scanTemplate(scanner templateScanner) (*templatedomain.Template, error) {
	var (
		tpl            templatedomain.Template
		recurrenceType string
		configBytes    []byte
	)

	if err := scanner.Scan(
		&tpl.ID,
		&tpl.PatientID,
		&tpl.Title,
		&tpl.Description,
		&recurrenceType,
		&configBytes,
		&tpl.Active,
		&tpl.CreatedAt,
		&tpl.UpdatedAt,
	); err != nil {
		return nil, err
	}

	tpl.RecurrenceType = templatedomain.RecurrenceType(recurrenceType)
	tpl.Config = configBytes
	return &tpl, nil
}
