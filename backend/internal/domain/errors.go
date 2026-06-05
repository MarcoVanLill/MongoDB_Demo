package domain

import "errors"

var (
	ErrStudentNotFound    = errors.New("student not found")
	ErrInvalidStudentID   = errors.New("invalid student id")
	ErrInvalidStudentData = errors.New("invalid student data")
)
