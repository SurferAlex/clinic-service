package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	PatientID   int64             `json:"patient_id"`
	ScheduledAt *time.Time        `json:"scheduled_at,omitempty"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	PatientID    int64             `json:"patient_id"`
	TemplateID   *int64            `json:"template_id,omitempty"`
	ScheduledAt  *time.Time        `json:"scheduled_at,omitempty"`
	ScheduledFor *time.Time        `json:"scheduled_for,omitempty"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:           task.ID,
		PatientID:    task.PatientID,
		TemplateID:   task.TemplateID,
		ScheduledAt:  task.ScheduledAt,
		ScheduledFor: task.ScheduledFor,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}
