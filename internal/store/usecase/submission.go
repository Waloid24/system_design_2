package usecase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Waloid24/system_design_2/internal/store/domain"
)

type CreateSubmissionInput struct {
	StudentID    string
	AssignmentID string
	FileName     string
	File         io.Reader
}

func (s *Service) CreateSubmission(ctx context.Context, input CreateSubmissionInput) (SubmissionDetails, error) {
	now := time.Now().UTC()
	artifact := domain.Artifact{
		ID:           uuid.NewString(),
		OriginalName: input.FileName,
		CreatedAt:    now,
	}
	submission := domain.Submission{
		ID:           uuid.NewString(),
		StudentID:    strings.TrimSpace(input.StudentID),
		AssignmentID: strings.TrimSpace(input.AssignmentID),
		ArtifactID:   artifact.ID,
		SubmittedAt:  now,
	}
	if err := submission.Validate(); err != nil {
		return SubmissionDetails{}, err
	}
	if input.File == nil {
		return SubmissionDetails{}, domain.ErrMissingFile
	}
	if err := artifact.Validate(); err != nil {
		return SubmissionDetails{}, err
	}

	size, err := s.storage.Save(ctx, artifact.ID, input.File)
	if err != nil {
		return SubmissionDetails{}, fmt.Errorf("save artifact: %w", err)
	}
	artifact.SizeBytes = size
	details := SubmissionDetails{Submission: submission, Artifact: artifact}
	if err := s.repo.Create(ctx, details); err != nil {
		// A canceled upload request must not prevent cleanup.
		cleanupErr := s.storage.Delete(context.WithoutCancel(ctx), artifact.ID)
		return SubmissionDetails{}, errors.Join(fmt.Errorf("register submission: %w", err), cleanupErr)
	}
	return details, nil
}

func (s *Service) GetSubmission(ctx context.Context, id string) (SubmissionDetails, error) {
	return s.repo.GetSubmission(ctx, id)
}

func (s *Service) ListAssignmentSubmissions(ctx context.Context, assignmentID string) ([]domain.Submission, error) {
	assignmentID = strings.TrimSpace(assignmentID)
	if assignmentID == "" {
		return nil, domain.ErrMissingAssignmentID
	}
	return s.repo.ListByAssignment(ctx, assignmentID)
}
