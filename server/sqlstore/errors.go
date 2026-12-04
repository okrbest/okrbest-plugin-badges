package sqlstore

import "errors"

// Errors returned when a requested row does not exist. The plugin recognizes
// them with errors.Is to show a translated message.
var (
	ErrBadgeNotFound = errors.New("badge not found")
	ErrTypeNotFound  = errors.New("type not found")
)
