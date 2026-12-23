package domain

import "errors"

var (
	ErrMissingStudentID    = errors.New("student ID is required")
	ErrMissingAssignmentID = errors.New("assignment ID is required")
	ErrMissingFileName     = errors.New("file name is required")
	ErrMissingFile         = errors.New("file is required")
	ErrSubmissionNotFound  = errors.New("submission not found")
	ErrArtifactNotFound    = errors.New("artifact not found")
)
