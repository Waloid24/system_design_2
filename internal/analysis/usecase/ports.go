package usecase

import (
	"context"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
)

type ReportRepository interface {
	// CreateIfAbsent returns false if another report already exists for the submission.
	CreateIfAbsent(ctx context.Context, report domain.BuildReport) (bool, error)
	GetBySubmissionID(ctx context.Context, submissionID string) (domain.BuildReport, error)
	ListByAssignment(ctx context.Context, assignmentID string) ([]domain.BuildReport, error)
}

type ArtifactProvider interface {
	GetArtifact(ctx context.Context, artifactID string) ([]byte, error)
}
