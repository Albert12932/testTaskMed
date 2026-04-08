package task

import (
	"context"
	"errors"
	"testing"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// --- GetOccurrences ---

func TestGetOccurrences_InvalidID(t *testing.T) {
	svc := NewService(&mockRepo{})

	_, err := svc.GetOccurrences(context.Background(), 0, date("2026-05-01"), date("2026-05-31"))

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestGetOccurrences_TaskNotFound(t *testing.T) {
	repo := &mockRepo{
		getByIDFn: func(_ context.Context, _ int64) (*taskdomain.Task, error) {
			return nil, taskdomain.ErrNotFound
		},
	}
	svc := NewService(repo)

	_, err := svc.GetOccurrences(context.Background(), 1, date("2026-05-01"), date("2026-05-31"))

	if !errors.Is(err, taskdomain.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestGetOccurrences_NoRecurrence(t *testing.T) {
	repo := &mockRepo{
		getByIDFn: func(_ context.Context, _ int64) (*taskdomain.Task, error) {
			return &taskdomain.Task{ID: 1, Recurrence: nil}, nil
		},
	}
	svc := NewService(repo)

	_, err := svc.GetOccurrences(context.Background(), 1, date("2026-05-01"), date("2026-05-31"))

	if !errors.Is(err, ErrNoRecurrence) {
		t.Errorf("expected ErrNoRecurrence, got %v", err)
	}
}

func TestGetOccurrences_FromAfterTo(t *testing.T) {
	svc := NewService(&mockRepo{})

	_, err := svc.GetOccurrences(context.Background(), 1, date("2026-05-31"), date("2026-05-01"))

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestGetOccurrences_RangeExceedsLimit(t *testing.T) {
	svc := NewService(&mockRepo{})

	from := date("2026-01-01")
	to := from.AddDate(0, 0, maxOccurrenceRangeDays+1)

	_, err := svc.GetOccurrences(context.Background(), 1, from, to)

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
}

func TestGetOccurrences_ValidReturnsCorrectDates(t *testing.T) {
	createdAt := date("2026-01-01")
	repo := &mockRepo{
		getByIDFn: func(_ context.Context, _ int64) (*taskdomain.Task, error) {
			return &taskdomain.Task{
				ID:        1,
				CreatedAt: createdAt,
				Recurrence: &taskdomain.RecurrenceConfig{
					Rule: "FREQ=MONTHLY;BYMONTHDAY=15",
				},
			}, nil
		},
	}
	svc := NewService(repo)

	got, err := svc.GetOccurrences(context.Background(), 1, date("2026-05-01"), date("2026-05-31"))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Format("2006-01-02") != "2026-05-15" {
		t.Errorf("expected [2026-05-15], got %v", formatDates(got))
	}
}

// --- Create ---

func TestCreate_AliasExpandedBeforeSave(t *testing.T) {
	var savedRule string
	repo := &mockRepo{
		createFn: func(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.Recurrence != nil {
				savedRule = task.Recurrence.Rule
			}
			return task, nil
		},
	}
	svc := NewService(repo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title:      "test",
		Status:     taskdomain.StatusNew,
		Recurrence: &taskdomain.RecurrenceConfig{Rule: "EVEN_DAYS"},
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := expandRule("EVEN_DAYS")
	if savedRule != want {
		t.Errorf("alias not expanded: got %q, want %q", savedRule, want)
	}
}

func TestCreate_InvalidRecurrence_RepoNotCalled(t *testing.T) {
	called := false
	repo := &mockRepo{
		createFn: func(_ context.Context, _ *taskdomain.Task) (*taskdomain.Task, error) {
			called = true
			return nil, nil
		},
	}
	svc := NewService(repo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title:      "test",
		Recurrence: &taskdomain.RecurrenceConfig{Rule: "FREQ=INVALID"},
	})

	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got %v", err)
	}
	if called {
		t.Error("repo.Create should not be called on invalid input")
	}
}

// --- Update ---

func TestUpdate_AliasExpandedBeforeSave(t *testing.T) {
	var savedRule string
	repo := &mockRepo{
		updateFn: func(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.Recurrence != nil {
				savedRule = task.Recurrence.Rule
			}
			return task, nil
		},
	}
	svc := NewService(repo)

	_, err := svc.Update(context.Background(), 1, UpdateInput{
		Title:      "test",
		Status:     taskdomain.StatusNew,
		Recurrence: &taskdomain.RecurrenceConfig{Rule: "ODD_DAYS"},
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := expandRule("ODD_DAYS")
	if savedRule != want {
		t.Errorf("alias not expanded: got %q, want %q", savedRule, want)
	}
}

func TestUpdate_RemoveRecurrence(t *testing.T) {
	var savedRecurrence *taskdomain.RecurrenceConfig
	repo := &mockRepo{
		updateFn: func(_ context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			savedRecurrence = task.Recurrence
			return task, nil
		},
	}
	svc := NewService(repo)

	_, err := svc.Update(context.Background(), 1, UpdateInput{
		Title:      "test",
		Status:     taskdomain.StatusNew,
		Recurrence: nil,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if savedRecurrence != nil {
		t.Errorf("expected nil recurrence in saved model, got %+v", savedRecurrence)
	}
}

