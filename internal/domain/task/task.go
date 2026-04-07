package task

import "time"

type Status string
type Kind string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"

	KindStandard          Kind = "standard"
	KindRecurringTemplate Kind = "recurring_template"
	KindGenerated         Kind = "generated"
)

type Task struct {
	ID           int64       `json:"id"`
	Title        string      `json:"title"`
	Description  string      `json:"description"`
	Status       Status      `json:"status"`
	Kind         Kind        `json:"kind"`
	ScheduledFor *time.Time  `json:"scheduled_for,omitempty"`
	SourceTaskID *int64      `json:"source_task_id,omitempty"`
	Recurrence   *Recurrence `json:"recurrence,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

func (k Kind) Valid() bool {
	switch k {
	case KindStandard, KindRecurringTemplate, KindGenerated:
		return true
	default:
		return false
	}
}
