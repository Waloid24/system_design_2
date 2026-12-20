package usecase

import (
	"context"
	"strings"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
)

func (s *Service) GetReport(ctx context.Context, submissionID string) (domain.BuildReport, error) {
	submissionID = strings.TrimSpace(submissionID)
	if submissionID == "" {
		return domain.BuildReport{}, domain.ErrMissingSubmissionID
	}
	return s.reports.GetBySubmissionID(ctx, submissionID)
}

func (s *Service) ListAssignmentReports(ctx context.Context, assignmentID string) ([]domain.BuildReport, error) {
	assignmentID = strings.TrimSpace(assignmentID)
	if assignmentID == "" {
		return nil, domain.ErrMissingAssignmentID
	}
	return s.reports.ListByAssignment(ctx, assignmentID)
}
