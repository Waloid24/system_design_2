package domain

import (
	"strings"
	"time"
)

type Submission struct {
	ID           string
	StudentID    string
	AssignmentID string
	ArtifactID   string
	SubmittedAt  time.Time
}

func (s Submission) Validate() error {
	if strings.TrimSpace(s.StudentID) == "" {
		return ErrMissingStudentID
	}
	if strings.TrimSpace(s.AssignmentID) == "" {
		return ErrMissingAssignmentID
	}
	return nil
}
