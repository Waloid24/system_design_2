package usecase

import (
	"context"
	"errors"
)

var ErrReportNotFound = errors.New("report not found")

type Store interface {
	CreateSubmission(context.Context, Upload) (Details, error)
	GetSubmission(ctx context.Context, id string) (Details, error)
	ListSubmissions(ctx context.Context, assignmentID string) ([]Submission, error)
	GetArtifact(ctx context.Context, id string) (Download, error)
}

type Analysis interface {
	Analyze(context.Context, Details) (Report, error)
	GetReport(ctx context.Context, submissionID string) (Report, error)
	ListReports(ctx context.Context, assignmentID string) ([]Report, error)
}
