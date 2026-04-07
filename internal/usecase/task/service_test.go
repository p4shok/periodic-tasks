package task

import (
	"context"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

func TestServiceGenerateCreatesOccurrences(t *testing.T) {
	repo := &stubRepository{
		templates: []taskdomain.Task{
			{
				ID:          10,
				Title:       "Patient rounds",
				Description: "Morning rounds",
				Status:      taskdomain.StatusNew,
				Kind:        taskdomain.KindRecurringTemplate,
				Recurrence: &taskdomain.Recurrence{
					Type:       taskdomain.RecurrenceDaily,
					EveryNDays: 2,
					StartsOn:   time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
				},
			},
		},
	}

	service := NewService(repo)
	service.now = func() time.Time {
		return time.Date(2026, 4, 7, 9, 0, 0, 0, time.UTC)
	}

	got, err := service.Generate(context.Background(), time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	if len(got) != 3 {
		t.Fatalf("Generate() len = %d, want 3", len(got))
	}

	wantDates := []time.Time{
		time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 3, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 4, 5, 0, 0, 0, 0, time.UTC),
	}
	for i := range got {
		if got[i].Kind != taskdomain.KindGenerated {
			t.Fatalf("Generate()[%d].Kind = %s, want %s", i, got[i].Kind, taskdomain.KindGenerated)
		}

		if got[i].ScheduledFor == nil || !got[i].ScheduledFor.Equal(wantDates[i]) {
			t.Fatalf("Generate()[%d].ScheduledFor = %v, want %v", i, got[i].ScheduledFor, wantDates[i])
		}
	}
}

type stubRepository struct {
	templates []taskdomain.Task
	generated []taskdomain.Task
}

func (r *stubRepository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return task, nil
}

func (r *stubRepository) CreateGenerated(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	created := *task
	created.ID = int64(len(r.generated) + 1)
	r.generated = append(r.generated, created)
	return &created, nil
}

func (r *stubRepository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	return nil, taskdomain.ErrNotFound
}

func (r *stubRepository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	return task, nil
}

func (r *stubRepository) Delete(ctx context.Context, id int64) error {
	return nil
}

func (r *stubRepository) List(ctx context.Context) ([]taskdomain.Task, error) {
	return nil, nil
}

func (r *stubRepository) ListRecurringTemplates(ctx context.Context) ([]taskdomain.Task, error) {
	return r.templates, nil
}
