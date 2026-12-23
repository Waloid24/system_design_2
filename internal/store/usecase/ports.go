package usecase

import (
	"context"
	"io"

	"github.com/Waloid24/system_design_2/internal/store/domain"
)

type SubmissionDetails struct {
	Submission domain.Submission
	Artifact   domain.Artifact
}

type SubmissionRepository interface {
	// Create persists both records atomically.
	Create(ctx context.Context, details SubmissionDetails) error
	GetSubmission(ctx context.Context, id string) (SubmissionDetails, error)
	ListByAssignment(ctx context.Context, assignmentID string) ([]domain.Submission, error)
	GetArtifact(ctx context.Context, id string) (domain.Artifact, error)
}

type ArtifactStorage interface {
	// Save returns the number of bytes written and removes partial writes on failure.
	Save(ctx context.Context, id string, src io.Reader) (int64, error)
	Open(ctx context.Context, id string) (io.ReadCloser, error)
	Delete(ctx context.Context, id string) error
}
