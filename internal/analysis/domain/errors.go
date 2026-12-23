package domain

import "errors"

var (
	ErrReportNotFound      = errors.New("report not found")
	ErrMissingSubmissionID = errors.New("submission ID is required")
	ErrMissingAssignmentID = errors.New("assignment ID is required")
	ErrMissingArtifactID   = errors.New("artifact ID is required")
	ErrMissingFileName     = errors.New("file name is required")
)
