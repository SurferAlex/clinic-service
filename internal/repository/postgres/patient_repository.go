package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
	patientdomain "example.com/taskservice/internal/domain/patient"
)

type PatientRepository struct {
	pool *pgxpool.Pool
}

func NewPatientRepository(pool *pgxpool.Pool) *PatientRepository {
	return &PatientRepository{pool: pool}
}

func (r *PatientRepository) Create(ctx context.Context, p *patientdomain.Patient) (*patientdomain.Patient, error) {
	const query = `
		INSERT INTO patients (full_name, created_at, updated_at)
		VALUES ($1, $2, $3)
		RETURNING id, full_name, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, query, p.FullName, p.CreatedAt, p.UpdatedAt)
	return scanPatient(row)
}

func (r *PatientRepository) GetByID(ctx context.Context, id int64) (*patientdomain.Patient, error) {
	const query = `
		SELECT id, full_name, created_at, updated_at
		FROM patients
		WHERE id = $1
	`
	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanPatient(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}
		return nil, err
	}
	return found, nil
}

type patientScanner interface {
	Scan(dest ...any) error
}

func scanPatient(scanner patientScanner) (*patientdomain.Patient, error) {
	var p patientdomain.Patient
	if err := scanner.Scan(&p.ID, &p.FullName, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	return &p, nil
}

