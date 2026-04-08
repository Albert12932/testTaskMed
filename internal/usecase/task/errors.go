package task

import "errors"

var (
	ErrInvalidInput  = errors.New("invalid task input")
	ErrNoRecurrence  = errors.New("task has no recurrence configuration")
)
