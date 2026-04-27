package errors

import (
	"errors"
)

var ErrInvalidName = errors.New("invalid profile name")
var ErrNotFound = errors.New("profile not found")
var ErrAlreadyExists = errors.New("profile already exists")
