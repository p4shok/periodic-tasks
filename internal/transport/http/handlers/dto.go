package handlers

import (
	"fmt"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const dateLayout = "2006-01-02"

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID           int64             `json:"id"`
	Title        string            `json:"title"`
	Description  string            `json:"description"`
	Status       taskdomain.Status `json:"status"`
	Kind         taskdomain.Kind   `json:"kind"`
	ScheduledFor *string           `json:"scheduled_for,omitempty"`
	SourceTaskID *int64            `json:"source_task_id,omitempty"`
	Recurrence   *recurrenceDTO    `json:"recurrence,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

type recurrenceDTO struct {
	Type          taskdomain.RecurrenceType `json:"type"`
	EveryNDays    int                       `json:"every_n_days,omitempty"`
	DayOfMonth    int                       `json:"day_of_month,omitempty"`
	SpecificDates []string                  `json:"specific_dates,omitempty"`
	Parity        taskdomain.DayParity      `json:"parity,omitempty"`
	StartsOn      *string                   `json:"starts_on,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:           task.ID,
		Title:        task.Title,
		Description:  task.Description,
		Status:       task.Status,
		Kind:         task.Kind,
		ScheduledFor: formatDatePointer(task.ScheduledFor),
		SourceTaskID: task.SourceTaskID,
		Recurrence:   newRecurrenceDTO(task.Recurrence),
		CreatedAt:    task.CreatedAt,
		UpdatedAt:    task.UpdatedAt,
	}
}

func (d *recurrenceDTO) toDomain() (*taskdomain.Recurrence, error) {
	if d == nil {
		return nil, nil
	}

	recurrence := &taskdomain.Recurrence{
		Type:       d.Type,
		EveryNDays: d.EveryNDays,
		DayOfMonth: d.DayOfMonth,
		Parity:     d.Parity,
	}
	if d.StartsOn != nil {
		startsOn, err := parseDate(*d.StartsOn)
		if err != nil {
			return nil, fmt.Errorf("invalid starts_on date")
		}

		recurrence.StartsOn = startsOn
	}

	if len(d.SpecificDates) > 0 {
		recurrence.SpecificDates = make([]time.Time, 0, len(d.SpecificDates))
		for _, value := range d.SpecificDates {
			date, err := parseDate(value)
			if err != nil {
				return nil, fmt.Errorf("invalid specific_dates value")
			}

			recurrence.SpecificDates = append(recurrence.SpecificDates, date)
		}
	}

	return recurrence, nil
}

func newRecurrenceDTO(recurrence *taskdomain.Recurrence) *recurrenceDTO {
	if recurrence == nil {
		return nil
	}

	dto := &recurrenceDTO{
		Type:       recurrence.Type,
		EveryNDays: recurrence.EveryNDays,
		DayOfMonth: recurrence.DayOfMonth,
		Parity:     recurrence.Parity,
	}
	if len(recurrence.SpecificDates) > 0 {
		dto.SpecificDates = make([]string, 0, len(recurrence.SpecificDates))
		for _, value := range recurrence.SpecificDates {
			dto.SpecificDates = append(dto.SpecificDates, value.Format(dateLayout))
		}
	}
	if !recurrence.StartsOn.IsZero() {
		startsOn := recurrence.StartsOn.Format(dateLayout)
		dto.StartsOn = &startsOn
	}

	return dto
}

func parseDate(value string) (time.Time, error) {
	return time.Parse(dateLayout, value)
}

func formatDatePointer(value *time.Time) *string {
	if value == nil {
		return nil
	}

	formatted := value.Format(dateLayout)
	return &formatted
}
