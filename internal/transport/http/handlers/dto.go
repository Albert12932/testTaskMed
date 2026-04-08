package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type recurrenceDTO struct {
	Rule  string   `json:"rule,omitempty"`
	Dates []string `json:"dates,omitempty"`
}

func recurrenceDTOFromDomain(r *taskdomain.RecurrenceConfig) *recurrenceDTO {
	if r == nil {
		return nil
	}
	return &recurrenceDTO{Rule: r.Rule, Dates: r.Dates}
}

func recurrenceDTOToDomain(r *recurrenceDTO) *taskdomain.RecurrenceConfig {
	if r == nil {
		return nil
	}
	return &taskdomain.RecurrenceConfig{Rule: r.Rule, Dates: r.Dates}
}

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Recurrence:  recurrenceDTOFromDomain(task.Recurrence),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

type occurrencesDTO struct {
	TaskID      int64    `json:"task_id"`
	From        string   `json:"from"`
	To          string   `json:"to"`
	Occurrences []string `json:"occurrences"`
}
