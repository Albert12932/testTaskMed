package task

import (
	"context"

	taskdomain "example.com/taskservice/internal/domain/task"
)

// mockRepo реализует интерфейс Repository для тестов.
// Каждый метод делегирует в соответствующую функцию, если она задана.
type mockRepo struct {
	createFn  func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	getByIDFn func(ctx context.Context, id int64) (*taskdomain.Task, error)
	updateFn  func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	deleteFn  func(ctx context.Context, id int64) error
	listFn    func(ctx context.Context) ([]taskdomain.Task, error)
}

func (m *mockRepo) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	if m.createFn != nil {
		return m.createFn(ctx, task)
	}
	return task, nil
}

func (m *mockRepo) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, taskdomain.ErrNotFound
}

func (m *mockRepo) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, task)
	}
	return task, nil
}

func (m *mockRepo) Delete(ctx context.Context, id int64) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func (m *mockRepo) List(ctx context.Context) ([]taskdomain.Task, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return nil, nil
}
