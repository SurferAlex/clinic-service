package task

import "errors"

var ErrNotFound = errors.New("task not found")

var ErrConflict = errors.New("task conflict")
