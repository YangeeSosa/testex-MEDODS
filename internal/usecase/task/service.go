package task

import (
	"context"
	"fmt"
	"sort"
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
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
		IsTemplate:  normalized.Recurrence.Type != taskdomain.RecurrenceNone,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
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

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
		IsTemplate:  normalized.Recurrence.Type != taskdomain.RecurrenceNone,
		UpdatedAt:   s.now(),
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

func (s *Service) GenerateForDate(ctx context.Context, day time.Time) ([]taskdomain.Task, error) {
	target := normalizeToDate(day)
	allTasks, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	existingBySource := make(map[int64]struct{})
	for i := range allTasks {
		item := allTasks[i]
		if item.SourceTaskID == nil || item.ScheduledFor == nil {
			continue
		}
		if isSameDate(*item.ScheduledFor, target) {
			existingBySource[*item.SourceTaskID] = struct{}{}
		}
	}

	generated := make([]taskdomain.Task, 0)
	for i := range allTasks {
		template := allTasks[i]
		if !template.IsTemplate {
			continue
		}
		if !template.Recurrence.Matches(target, template.CreatedAt) {
			continue
		}
		if _, exists := existingBySource[template.ID]; exists {
			continue
		}

		sourceID := template.ID
		scheduledFor := target
		now := s.now()

		created, err := s.repo.Create(ctx, &taskdomain.Task{
			Title:        template.Title,
			Description:  template.Description,
			Status:       taskdomain.StatusNew,
			Recurrence:   taskdomain.DefaultRecurrence(),
			IsTemplate:   false,
			SourceTaskID: &sourceID,
			ScheduledFor: &scheduledFor,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
		if err != nil {
			return nil, err
		}

		existingBySource[template.ID] = struct{}{}
		generated = append(generated, *created)
	}

	return generated, nil
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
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

	normalizedRecurrence, err := validateRecurrence(input.Recurrence)
	if err != nil {
		return CreateInput{}, err
	}
	input.Recurrence = normalizedRecurrence

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	normalizedRecurrence, err := validateRecurrence(input.Recurrence)
	if err != nil {
		return UpdateInput{}, err
	}
	input.Recurrence = normalizedRecurrence

	return input, nil
}

func validateRecurrence(input taskdomain.Recurrence) (taskdomain.Recurrence, error) {
	if input.Type == "" {
		return taskdomain.DefaultRecurrence(), nil
	}

	if !input.Type.Valid() {
		return taskdomain.Recurrence{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch input.Type {
	case taskdomain.RecurrenceNone:
		return taskdomain.DefaultRecurrence(), nil
	case taskdomain.RecurrenceDaily:
		if input.EveryNDays <= 0 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: every_n_days must be > 0 for daily recurrence", ErrInvalidInput)
		}
		return taskdomain.Recurrence{
			Type:       taskdomain.RecurrenceDaily,
			EveryNDays: input.EveryNDays,
		}, nil
	case taskdomain.RecurrenceMonthly:
		if input.DayOfMonth < 1 || input.DayOfMonth > 30 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: day_of_month must be in range 1..30", ErrInvalidInput)
		}
		return taskdomain.Recurrence{
			Type:       taskdomain.RecurrenceMonthly,
			DayOfMonth: input.DayOfMonth,
		}, nil
	case taskdomain.RecurrenceSpecificDates:
		if len(input.Dates) == 0 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: dates are required for specific_dates recurrence", ErrInvalidInput)
		}

		normalizedDates := make([]string, 0, len(input.Dates))
		seen := make(map[string]struct{})

		for _, raw := range input.Dates {
			parsed, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
			if err != nil {
				return taskdomain.Recurrence{}, fmt.Errorf("%w: dates must be in YYYY-MM-DD format", ErrInvalidInput)
			}

			formatted := parsed.Format("2006-01-02")
			if _, ok := seen[formatted]; ok {
				continue
			}
			seen[formatted] = struct{}{}
			normalizedDates = append(normalizedDates, formatted)
		}

		sort.Strings(normalizedDates)
		return taskdomain.Recurrence{
			Type:  taskdomain.RecurrenceSpecificDates,
			Dates: normalizedDates,
		}, nil
	case taskdomain.RecurrenceEvenDays:
		return taskdomain.Recurrence{Type: taskdomain.RecurrenceEvenDays}, nil
	case taskdomain.RecurrenceOddDays:
		return taskdomain.Recurrence{Type: taskdomain.RecurrenceOddDays}, nil
	default:
		return taskdomain.Recurrence{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}
}

func normalizeToDate(value time.Time) time.Time {
	utc := value.UTC()
	return time.Date(utc.Year(), utc.Month(), utc.Day(), 0, 0, 0, 0, time.UTC)
}

func isSameDate(left time.Time, right time.Time) bool {
	return normalizeToDate(left).Equal(normalizeToDate(right))
}
