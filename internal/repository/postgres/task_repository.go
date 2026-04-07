package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title, description, status, kind, scheduled_for, source_task_id, recurrence, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING
			id, title, description, status, kind, scheduled_for, source_task_id, recurrence, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.Kind,
		task.ScheduledFor,
		task.SourceTaskID,
		marshalRecurrence(task.Recurrence),
		task.CreatedAt,
		task.UpdatedAt,
	)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) CreateGenerated(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title, description, status, kind, scheduled_for, source_task_id, created_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (source_task_id, scheduled_for) DO NOTHING
		RETURNING
			id, title, description, status, kind, scheduled_for, source_task_id, recurrence, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.Kind,
		task.ScheduledFor,
		task.SourceTaskID,
		task.CreatedAt,
		task.UpdatedAt,
	)

	created, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, nil
		}

		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT
			id, title, description, status, kind, scheduled_for, source_task_id, recurrence, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			kind = $4,
			scheduled_for = $5,
			source_task_id = $6,
			recurrence = $7,
			updated_at = $8
		WHERE id = $9
		RETURNING
			id, title, description, status, kind, scheduled_for, source_task_id, recurrence, created_at, updated_at
	`

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		task.Kind,
		task.ScheduledFor,
		task.SourceTaskID,
		marshalRecurrence(task.Recurrence),
		task.UpdatedAt,
		task.ID,
	)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT
			id, title, description, status, kind, scheduled_for, source_task_id, recurrence, created_at, updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) ListRecurringTemplates(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT
			id, title, description, status, kind, scheduled_for, source_task_id, recurrence, created_at, updated_at
		FROM tasks
		WHERE kind = $1
		ORDER BY id ASC
	`

	rows, err := r.pool.Query(ctx, query, taskdomain.KindRecurringTemplate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task            taskdomain.Task
		status          string
		kind            string
		scheduledFor    *time.Time
		sourceTaskID    *int64
		recurrenceBytes []byte
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&kind,
		&scheduledFor,
		&sourceTaskID,
		&recurrenceBytes,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.Kind = taskdomain.Kind(kind)
	task.ScheduledFor = scheduledFor
	task.SourceTaskID = sourceTaskID

	recurrence, err := unmarshalRecurrence(recurrenceBytes)
	if err != nil {
		return nil, err
	}

	task.Recurrence = recurrence

	return &task, nil
}

func marshalRecurrence(recurrence *taskdomain.Recurrence) []byte {
	if recurrence == nil {
		return nil
	}

	payload, err := json.Marshal(recurrence)
	if err != nil {
		return nil
	}

	return payload
}

func unmarshalRecurrence(payload []byte) (*taskdomain.Recurrence, error) {
	if len(payload) == 0 {
		return nil, nil
	}

	var recurrence taskdomain.Recurrence
	if err := json.Unmarshal(payload, &recurrence); err != nil {
		return nil, err
	}

	return &recurrence, nil
}
