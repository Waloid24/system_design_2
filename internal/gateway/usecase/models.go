package usecase

import (
	"io"
	"time"
)

type Upload struct {
	StudentID    string
	AssignmentID string
	FileName     string
	File         io.Reader
}

type Submission struct {
	ID           string
	StudentID    string
	AssignmentID string
	ArtifactID   string
	SubmittedAt  time.Time
}

type Artifact struct {
	ID           string
	OriginalName string
	SizeBytes    int64
	CreatedAt    time.Time
}

type Details struct {
	Submission Submission
	Artifact   Artifact
}

type Download struct {
	FileName string
	Data     []byte
}

type Check struct {
	Name    string
	Passed  bool
	Message string
}

const (
	Passed      = "PASSED"
	Failed      = "FAILED"
	NotAnalyzed = "NOT_ANALYZED"
)

type Report struct {
	ID           string
	SubmissionID string
	AssignmentID string
	Status       string
	Success      bool
	Checks       []Check
	AnalyzedAt   time.Time
}
