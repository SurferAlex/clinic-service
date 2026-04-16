package template

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type RecurrenceType string

const (
	RecurrenceTypeDaily   RecurrenceType = "daily"
	RecurrenceTypeMonthly RecurrenceType = "monthly"
	RecurrenceTypeDates   RecurrenceType = "dates"
	RecurrenceTypeEven    RecurrenceType = "even_days"
	RecurrenceTypeOdd     RecurrenceType = "odd_days"
)

type JSONB = json.RawMessage

type Template struct {
	ID             int64          `json:"id"`
	PatientID       int64          `json:"patient_id"`
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	RecurrenceType RecurrenceType `json:"recurrence_type"`
	Config         JSONB          `json:"config"`
	Active         bool           `json:"active"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (t *Template) Validate() error {
	if t.Title == "" {
		return errors.New("title is required")
	}
	if !t.RecurrenceType.Valid() {
		return fmt.Errorf("invalid recurrence_type")
	}

	return nil
}

func (rt RecurrenceType) Valid() bool {
	switch rt {
	case RecurrenceTypeDaily, RecurrenceTypeMonthly, RecurrenceTypeDates, RecurrenceTypeEven, RecurrenceTypeOdd:
		return true
	default:
		return false
	}
}
