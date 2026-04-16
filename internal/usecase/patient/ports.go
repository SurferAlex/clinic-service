package patient

import (
	"context"

	patientdomain "example.com/taskservice/internal/domain/patient"
)

type Repository interface {
	Create(ctx context.Context, p *patientdomain.Patient) (*patientdomain.Patient, error)
	GetByID(ctx context.Context, id int64) (*patientdomain.Patient, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*patientdomain.Patient, error)
	GetByID(ctx context.Context, id int64) (*patientdomain.Patient, error)
}

type CreateInput struct {
	FullName string
}

