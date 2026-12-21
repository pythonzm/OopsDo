package domain

import "errors"

var (
	ErrEmptyTitle           = errors.New("title cannot be empty")
	ErrEmptyName            = errors.New("name cannot be empty")
	ErrListNotFound         = errors.New("list not found")
	ErrTaskNotFound         = errors.New("task not found")
	ErrSubtaskNotFound      = errors.New("subtask not found")
	ErrCannotDeleteLastList = errors.New("cannot delete the last remaining list")
	ErrInvalidSortMode      = errors.New("invalid sort mode")
	ErrInvalidPriority      = errors.New("invalid priority")
	ErrSortModeNotManual    = errors.New("reordering tasks is only allowed in manual sort mode")
	ErrTaskAlreadyCompleted = errors.New("cannot snooze a completed task")
	ErrInvalidSnooze        = errors.New("snooze duration must be positive")
	ErrNothingToUndo        = errors.New("nothing to undo")
	ErrInvalidLink          = errors.New("link target cannot be empty")
	ErrLinkNotFound         = errors.New("link not found")
	ErrInvalidRecurrence    = errors.New("invalid recurrence rule")
	ErrInvalidAgentState    = errors.New("invalid agent state")
	ErrInvalidLanguage      = errors.New("invalid language mode")
	ErrProRequired          = errors.New("PinTodo Pro license required")
)
