package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	now := s.now()
	normalized, err := validateCreateInput(input, now)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
	}
	model.Kind = taskdomain.KindStandard
	if model.Recurrence != nil {
		model.Kind = taskdomain.KindRecurringTemplate
	}
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) Generate(ctx context.Context, from, to time.Time) ([]taskdomain.Task, error) {
	from = normalizeDate(from)
	to = normalizeDate(to)
	if from.After(to) {
		return nil, fmt.Errorf("%w: from date must be before or equal to to date", ErrInvalidInput)
	}

	templates, err := s.repo.ListRecurringTemplates(ctx)
	if err != nil {
		return nil, err
	}

	generated := make([]taskdomain.Task, 0)
	for i := range templates {
		template := templates[i]
		if template.Recurrence == nil {
			continue
		}

		dates, err := template.Recurrence.OccurrencesBetween(from, to)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
		}

		for _, scheduledFor := range dates {
			sourceTaskID := template.ID
			task := &taskdomain.Task{
				Title:        template.Title,
				Description:  template.Description,
				Status:       template.Status,
				Kind:         taskdomain.KindGenerated,
				ScheduledFor: timePtr(scheduledFor),
				SourceTaskID: &sourceTaskID,
				CreatedAt:    s.now(),
				UpdatedAt:    s.now(),
			}

			created, err := s.repo.CreateGenerated(ctx, task)
			if err != nil {
				return nil, err
			}

			if created != nil {
				generated = append(generated, *created)
			}
		}
	}

	return generated, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalized, err := validateUpdateInput(input, s.now())
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:           id,
		Title:        normalized.Title,
		Description:  normalized.Description,
		Status:       normalized.Status,
		Kind:         existing.Kind,
		Recurrence:   existing.Recurrence,
		ScheduledFor: existing.ScheduledFor,
		SourceTaskID: existing.SourceTaskID,
		CreatedAt:    existing.CreatedAt,
		UpdatedAt:    s.now(),
	}

	if existing.Kind != taskdomain.KindGenerated {
		model.Recurrence = normalized.Recurrence
		model.Kind = taskdomain.KindStandard
		if normalized.Recurrence != nil {
			model.Kind = taskdomain.KindRecurringTemplate
		}
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func validateCreateInput(input CreateInput, now time.Time) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	recurrence, err := input.Recurrence.Normalize(now)
	if err != nil {
		return CreateInput{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	input.Recurrence = recurrence

	return input, nil
}

func validateUpdateInput(input UpdateInput, now time.Time) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	recurrence, err := input.Recurrence.Normalize(now)
	if err != nil {
		return UpdateInput{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	input.Recurrence = recurrence

	return input, nil
}

func normalizeDate(value time.Time) time.Time {
	return time.Date(value.UTC().Year(), value.UTC().Month(), value.UTC().Day(), 0, 0, 0, 0, time.UTC)
}

func timePtr(value time.Time) *time.Time {
	return &value
}
