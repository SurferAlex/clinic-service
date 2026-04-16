package template

import (
	"context"
	"fmt"
	"strings"
	"time"

	templatedomain "example.com/taskservice/internal/domain/template"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*templatedomain.Template, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now()
	model := &templatedomain.Template{
		PatientID:      normalized.PatientID,
		Title:          normalized.Title,
		Description:    normalized.Description,
		RecurrenceType: normalized.RecurrenceType,
		Config:         normalized.Config,
		Active:         normalized.Active,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if !model.Active {
		model.Active = true
	}

	return s.repo.Create(ctx, model)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*templatedomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]templatedomain.Template, error) {
	return s.repo.List(ctx)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*templatedomain.Template, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &templatedomain.Template{
		ID:             id,
		PatientID:      normalized.PatientID,
		Title:          normalized.Title,
		Description:    normalized.Description,
		RecurrenceType: normalized.RecurrenceType,
		Config:         normalized.Config,
		Active:         normalized.Active,
		UpdatedAt:      s.now(),
	}

	return s.repo.Update(ctx, model)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.PatientID <= 0 {
		return CreateInput{}, fmt.Errorf("%w: patient_id must be positive", ErrInvalidInput)
	}
	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if !input.RecurrenceType.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid recurrence_type", ErrInvalidInput)
	}
	if len(input.Config) == 0 {
		input.Config = templatedomain.JSONB(`{}`)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.PatientID <= 0 {
		return UpdateInput{}, fmt.Errorf("%w: patient_id must be positive", ErrInvalidInput)
	}
	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if !input.RecurrenceType.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid recurrence_type", ErrInvalidInput)
	}
	if len(input.Config) == 0 {
		input.Config = templatedomain.JSONB(`{}`)
	}

	return input, nil
}
