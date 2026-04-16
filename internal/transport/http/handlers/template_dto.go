package handlers

import (
	"time"

	templatedomain "example.com/taskservice/internal/domain/template"
)

type templateMutationDTO struct {
	PatientID      int64                         `json:"patient_id"`
	Title          string                        `json:"title"`
	Description    string                        `json:"description"`
	RecurrenceType templatedomain.RecurrenceType `json:"recurrence_type"`
	Config         templatedomain.JSONB          `json:"config"`
	Active         bool                          `json:"active"`
}

type templateDTO struct {
	ID             int64                         `json:"id"`
	PatientID      int64                         `json:"patient_id"`
	Title          string                        `json:"title"`
	Description    string                        `json:"description"`
	RecurrenceType templatedomain.RecurrenceType `json:"recurrence_type"`
	Config         templatedomain.JSONB          `json:"config"`
	Active         bool                          `json:"active"`
	CreatedAt      time.Time                     `json:"created_at"`
	UpdatedAt      time.Time                     `json:"updated_at"`
}

func newTemplateDTO(tpl *templatedomain.Template) templateDTO {
	return templateDTO{
		ID:             tpl.ID,
		PatientID:      tpl.PatientID,
		Title:          tpl.Title,
		Description:    tpl.Description,
		RecurrenceType: tpl.RecurrenceType,
		Config:         tpl.Config,
		Active:         tpl.Active,
		CreatedAt:      tpl.CreatedAt,
		UpdatedAt:      tpl.UpdatedAt,
	}
}
