package task

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/teambition/rrule-go"

	taskdomain "example.com/taskservice/internal/domain/task"
)

const maxOccurrenceRangeDays = 366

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

	now := s.now()
	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		Recurrence:  normalized.Recurrence,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	return s.repo.Create(ctx, model)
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
		UpdatedAt:   s.now(),
	}

	return s.repo.Update(ctx, model)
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

// GetOccurrences возвращает все даты в [from, to], когда задача должна выполняться.
func (s *Service) GetOccurrences(ctx context.Context, id int64, from, to time.Time) ([]time.Time, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	from = dateOnly(from)
	to = dateOnly(to)

	if from.After(to) {
		return nil, fmt.Errorf("%w: 'from' must be before or equal to 'to'", ErrInvalidInput)
	}

	if to.Sub(from) > maxOccurrenceRangeDays*24*time.Hour {
		return nil, fmt.Errorf("%w: date range must not exceed %d days", ErrInvalidInput, maxOccurrenceRangeDays)
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if task.Recurrence == nil {
		return nil, ErrNoRecurrence
	}

	occurrences, err := calcOccurrences(task.Recurrence, task.CreatedAt, from, to)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	return occurrences, nil
}

// expandRule заменяет короткие алиасы на полные RRule строки.
func expandRule(rule string) string {
	switch rule {
	case "EVEN_DAYS":
		return "FREQ=MONTHLY;BYMONTHDAY=2,4,6,8,10,12,14,16,18,20,22,24,26,28,30"
	case "ODD_DAYS":
		return "FREQ=MONTHLY;BYMONTHDAY=1,3,5,7,9,11,13,15,17,19,21,23,25,27,29,31"
	default:
		return rule
	}
}

// calcOccurrences вычисляет даты вхождений в диапазоне [from, to].
// anchor используется как DTSTART для RRule.
func calcOccurrences(cfg *taskdomain.RecurrenceConfig, anchor, from, to time.Time) ([]time.Time, error) {
	result := make([]time.Time, 0)

	if cfg.Rule != "" {
		r, err := rrule.StrToRRule(cfg.Rule)
		if err != nil {
			return nil, fmt.Errorf("invalid rrule: %w", err)
		}

		// Игнорируем DTSTART из строки, всегда берём дату создания задачи.
		opt := r.OrigOptions
		opt.Dtstart = dateOnly(anchor)

		r, err = rrule.NewRRule(opt)
		if err != nil {
			return nil, err
		}

		result = append(result, r.Between(from, to, true)...)
	}

	// Добавляем конкретные даты, пропуская дубли и даты вне диапазона.
	seen := make(map[string]bool, len(result))
	for _, t := range result {
		seen[t.Format("2006-01-02")] = true
	}

	for _, dateStr := range cfg.Dates {
		t, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return nil, fmt.Errorf("invalid date %q, expected YYYY-MM-DD", dateStr)
		}
		t = dateOnly(t)
		key := t.Format("2006-01-02")
		if seen[key] || t.Before(from) || t.After(to) {
			continue
		}
		seen[key] = true
		result = append(result, t)
	}

	sort.Slice(result, func(i, j int) bool { return result[i].Before(result[j]) })
	return result, nil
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

	if input.Recurrence != nil {
		if err := validateRecurrence(input.Recurrence); err != nil {
			return CreateInput{}, err
		}
		// Разворачиваем алиас перед сохранением, чтобы в БД хранилась полная строка.
		// Создаём новый объект, чтобы не мутировать данные вызывающего через указатель.
		input.Recurrence = &taskdomain.RecurrenceConfig{
			Rule:  expandRule(input.Recurrence.Rule),
			Dates: input.Recurrence.Dates,
		}
	}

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

	if input.Recurrence != nil {
		if err := validateRecurrence(input.Recurrence); err != nil {
			return UpdateInput{}, err
		}
		// Разворачиваем алиас перед сохранением, чтобы в БД хранилась полная строка.
		// Создаём новый объект, чтобы не мутировать данные вызывающего через указатель.
		input.Recurrence = &taskdomain.RecurrenceConfig{
			Rule:  expandRule(input.Recurrence.Rule),
			Dates: input.Recurrence.Dates,
		}
	}

	return input, nil
}

func validateRecurrence(r *taskdomain.RecurrenceConfig) error {
	if r == nil {
		return nil
	}
	if r.Rule == "" && len(r.Dates) == 0 {
		return fmt.Errorf("%w: recurrence: provide at least one of: rule, dates", ErrInvalidInput)
	}
	if r.Rule != "" {
		if _, err := rrule.StrToRRule(expandRule(r.Rule)); err != nil {
			return fmt.Errorf("%w: recurrence: invalid rrule: %v", ErrInvalidInput, err)
		}
	}
	for _, d := range r.Dates {
		if _, err := time.Parse("2006-01-02", d); err != nil {
			return fmt.Errorf("%w: recurrence: invalid date %q, expected YYYY-MM-DD", ErrInvalidInput, d)
		}
	}
	return nil
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
