package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  recurrenceDTO     `json:"recurrence"`
}

type recurrenceDTO struct {
	Type       taskdomain.RecurrenceType `json:"type"`
	EveryNDays int                       `json:"every_n_days,omitempty"`
	DayOfMonth int                       `json:"day_of_month,omitempty"`
	Dates      []string                  `json:"dates,omitempty"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	Recurrence   recurrenceDTO     `json:"recurrence"`
	IsTemplate   bool              `json:"is_template"`
	SourceTaskID *int64            `json:"source_task_id,omitempty"`
	ScheduledFor *time.Time        `json:"scheduled_for,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Recurrence: recurrenceDTO{
			Type:       task.Recurrence.Type,
			EveryNDays: task.Recurrence.EveryNDays,
			DayOfMonth: task.Recurrence.DayOfMonth,
			Dates:      task.Recurrence.Dates,
		},
		IsTemplate:   task.IsTemplate,
		SourceTaskID: task.SourceTaskID,
		ScheduledFor: task.ScheduledFor,
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}
