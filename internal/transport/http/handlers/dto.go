package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type recurrenceDTO struct {
	Type          string   `json:"type"`
	Interval      int      `json:"interval,omitempty"`
	DayOfMonth    int      `json:"day_of_month,omitempty"`
	SpecificDates []string `json:"specific_dates,omitempty"`
}

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID              int64              `json:"id"`
	Title           string             `json:"title"`
	Description     string             `json:"description"`
	Status          taskdomain.Status  `json:"status"`
	CreatedAt       time.Time          `json:"created_at"`
	UpdatedAt       time.Time          `json:"updated_at"`
	IsRecurringTask bool               `json:"is_recurring_task"`
	Recurrence      *recurrenceDTO     `json:"recurrence,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	dto := taskDTO{
		ID:              task.ID,
		Title:           task.Title,
		Description:     task.Description,
		Status:          task.Status,
		CreatedAt:       task.CreatedAt,
		UpdatedAt:       task.UpdatedAt,
		IsRecurringTask: task.IsRecurringTask,
	}

	if task.Recurrence != nil {
		dto.Recurrence = &recurrenceDTO{
			Type:          string(task.Recurrence.Type),
			Interval:      task.Recurrence.Interval,
			DayOfMonth:    task.Recurrence.DayOfMonth,
			SpecificDates: task.Recurrence.SpecificDates,
		}
	}

	return dto
}

func toDomainRecurrence(dto *recurrenceDTO) *taskdomain.RecurrenceSettings {
	if dto == nil {
		return nil
	}
	return &taskdomain.RecurrenceSettings{
		Type:          taskdomain.RecurrenceType(dto.Type),
		Interval:      dto.Interval,
		DayOfMonth:    dto.DayOfMonth,
		SpecificDates: dto.SpecificDates,
	}
}
