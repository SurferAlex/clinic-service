package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	patientdomain "example.com/taskservice/internal/domain/patient"
	taskdomain "example.com/taskservice/internal/domain/task"
	templatedomain "example.com/taskservice/internal/domain/template"
)

type TemplateRepository interface {
	List(ctx context.Context) ([]templatedomain.Template, error)
	ListByPatientID(ctx context.Context, patientID int64) ([]templatedomain.Template, error)
}

type TaskRepository interface {
	CreateIdempotent(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
}

type PatientRepository interface {
	GetByID(ctx context.Context, id int64) (*patientdomain.Patient, error)
}

type Service struct {
	templates TemplateRepository
	tasks     TaskRepository
	patients  PatientRepository
	now       func() time.Time
}

func NewService(templates TemplateRepository, tasks TaskRepository, patients PatientRepository) *Service {
	return &Service{
		templates: templates,
		tasks:     tasks,
		now:       func() time.Time { return time.Now().UTC() },
	}
}

type GenerateResult struct {
	Created int `json:"created"`
}

func (s *Service) Generate(ctx context.Context, from, to time.Time) (GenerateResult, error) {
	if to.Before(from) {
		return GenerateResult{}, fmt.Errorf("to must be >= from")
	}

	from = dateOnlyUTC(from)
	to = dateOnlyUTC(to)

	templates, err := s.templates.List(ctx)
	if err != nil {
		return GenerateResult{}, err
	}

	created := 0
	for i := range templates {
		tpl := templates[i]
		if !tpl.Active {
			continue
		}

		dates, err := datesForTemplate(tpl, from, to)
		if err != nil {
			return GenerateResult{}, err
		}

		for _, d := range dates {
			templateID := tpl.ID
			now := s.now()
			scheduledAt := d
			scheduledFor := dateOnlyUTC(d)
			createdTask, err := s.tasks.CreateIdempotent(ctx, &taskdomain.Task{
				PatientID:    tpl.PatientID,
				TemplateID:   &templateID,
				ScheduledAt:  &scheduledAt,
				ScheduledFor: &scheduledFor,
				Title:        tpl.Title,
				Description:  tpl.Description,
				Status:       taskdomain.StatusNew,
				CreatedAt:    now,
				UpdatedAt:    now,
			})
			if err != nil {
				return GenerateResult{}, err
			}
			if createdTask == nil {
				continue
			}
			created++
		}
	}

	return GenerateResult{Created: created}, nil
}

func (s *Service) GenerateByPatient(ctx context.Context, patientID int64, from, to time.Time) (GenerateResult, error) {
	if patientID <= 0 {
		return GenerateResult{}, fmt.Errorf("patient_id must be positive")
	}
	if to.Before(from) {
		return GenerateResult{}, fmt.Errorf("to must be >= from")
	}

	if s.patients != nil {
		if _, err := s.patients.GetByID(ctx, patientID); err != nil {
			return GenerateResult{}, err
		}
	}

	from = dateOnlyUTC(from)
	to = dateOnlyUTC(to)

	templates, err := s.templates.ListByPatientID(ctx, patientID)
	if err != nil {
		return GenerateResult{}, err
	}

	created := 0
	for i := range templates {
		tpl := templates[i]
		if !tpl.Active {
			continue
		}

		dates, err := datesForTemplate(tpl, from, to)
		if err != nil {
			return GenerateResult{}, err
		}

		for _, d := range dates {
			templateID := tpl.ID
			now := s.now()
			scheduledAt := d
			scheduledFor := dateOnlyUTC(d)
			createdTask, err := s.tasks.CreateIdempotent(ctx, &taskdomain.Task{
				PatientID:    tpl.PatientID,
				TemplateID:   &templateID,
				ScheduledAt:  &scheduledAt,
				ScheduledFor: &scheduledFor,
				Title:        tpl.Title,
				Description:  tpl.Description,
				Status:       taskdomain.StatusNew,
				CreatedAt:    now,
				UpdatedAt:    now,
			})
			if err != nil {
				return GenerateResult{}, err
			}
			if createdTask == nil {
				continue
			}
			created++
		}
	}

	return GenerateResult{Created: created}, nil
}

func dateOnlyUTC(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func datesForTemplate(tpl templatedomain.Template, from, to time.Time) ([]time.Time, error) {
	switch tpl.RecurrenceType {
	case templatedomain.RecurrenceTypeDaily:
		var cfg struct {
			EveryNDays int    `json:"every_n_days"`
			StartDate  string `json:"start_date"`
			Time       string `json:"time"`
		}
		_ = json.Unmarshal(tpl.Config, &cfg)
		if cfg.EveryNDays <= 0 {
			cfg.EveryNDays = 1
		}
		start := from
		if cfg.StartDate != "" {
			parsed, err := time.ParseInLocation("2006-01-02", cfg.StartDate, time.UTC)
			if err != nil {
				return nil, fmt.Errorf("invalid start_date: %w", err)
			}
			start = dateOnlyUTC(parsed)
		}
		if start.Before(from) {
			start = from
		}
		out := make([]time.Time, 0)
		for d := start; !d.After(to); d = d.AddDate(0, 0, cfg.EveryNDays) {
			at, err := applyTime(d, cfg.Time)
			if err != nil {
				return nil, err
			}
			out = append(out, at)
		}
		return out, nil

	case templatedomain.RecurrenceTypeMonthly:
		var cfg struct {
			DayOfMonth int `json:"day_of_month"`
			Time       string `json:"time"`
		}
		if err := json.Unmarshal(tpl.Config, &cfg); err != nil {
			return nil, fmt.Errorf("invalid config: %w", err)
		}
		if cfg.DayOfMonth < 1 || cfg.DayOfMonth > 30 {
			return nil, fmt.Errorf("day_of_month must be 1..30")
		}
		out := make([]time.Time, 0)
		cursor := time.Date(from.Year(), from.Month(), 1, 0, 0, 0, 0, time.UTC)
		endMonth := time.Date(to.Year(), to.Month(), 1, 0, 0, 0, 0, time.UTC)
		for !cursor.After(endMonth) {
			d := time.Date(cursor.Year(), cursor.Month(), cfg.DayOfMonth, 0, 0, 0, 0, time.UTC)
			if !d.Before(from) && !d.After(to) {
				at, err := applyTime(d, cfg.Time)
				if err != nil {
					return nil, err
				}
				out = append(out, at)
			}
			cursor = cursor.AddDate(0, 1, 0)
		}
		return out, nil

	case templatedomain.RecurrenceTypeDates:
		var cfg struct {
			Dates []string `json:"dates"`
			Time  string   `json:"time"`
		}
		if err := json.Unmarshal(tpl.Config, &cfg); err != nil {
			return nil, fmt.Errorf("invalid config: %w", err)
		}
		out := make([]time.Time, 0)
		for _, raw := range cfg.Dates {
			parsed, err := time.ParseInLocation("2006-01-02", raw, time.UTC)
			if err != nil {
				return nil, fmt.Errorf("invalid date %q: %w", raw, err)
			}
			d := dateOnlyUTC(parsed)
			if !d.Before(from) && !d.After(to) {
				at, err := applyTime(d, cfg.Time)
				if err != nil {
					return nil, err
				}
				out = append(out, at)
			}
		}
		return out, nil

	case templatedomain.RecurrenceTypeEven, templatedomain.RecurrenceTypeOdd:
		var cfg struct {
			Time string `json:"time"`
		}
		_ = json.Unmarshal(tpl.Config, &cfg)
		wantEven := tpl.RecurrenceType == templatedomain.RecurrenceTypeEven
		out := make([]time.Time, 0)
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			day := d.Day()
			if (day%2 == 0) == wantEven {
				at, err := applyTime(d, cfg.Time)
				if err != nil {
					return nil, err
				}
				out = append(out, at)
			}
		}
		return out, nil

	default:
		return nil, fmt.Errorf("unsupported recurrence_type: %s", tpl.RecurrenceType)
	}
}

func applyTime(date time.Time, hhmm string) (time.Time, error) {
	if hhmm == "" {
		return dateOnlyUTC(date), nil
	}
	parsed, err := time.ParseInLocation("15:04", hhmm, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid time (HH:MM): %w", err)
	}
	d := dateOnlyUTC(date)
	return time.Date(d.Year(), d.Month(), d.Day(), parsed.Hour(), parsed.Minute(), 0, 0, time.UTC), nil
}
