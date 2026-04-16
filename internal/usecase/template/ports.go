package template

import (
	"context"

	templatedomain "example.com/taskservice/internal/domain/template"
)

type Repository interface {
	Create(ctx context.Context, tpl *templatedomain.Template) (*templatedomain.Template, error)
	GetByID(ctx context.Context, id int64) (*templatedomain.Template, error)
	List(ctx context.Context) ([]templatedomain.Template, error)
	Update(ctx context.Context, tpl *templatedomain.Template) (*templatedomain.Template, error)
	Delete(ctx context.Context, id int64) error
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*templatedomain.Template, error)
	GetByID(ctx context.Context, id int64) (*templatedomain.Template, error)
	List(ctx context.Context) ([]templatedomain.Template, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*templatedomain.Template, error)
	Delete(ctx context.Context, id int64) error
}

type CreateInput struct {
	PatientID      int64
	Title          string
	Description    string
	RecurrenceType templatedomain.RecurrenceType
	Config         templatedomain.JSONB
	Active         bool
}

type UpdateInput struct {
	PatientID      int64
	Title          string
	Description    string
	RecurrenceType templatedomain.RecurrenceType
	Config         templatedomain.JSONB
	Active         bool
}

