package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Waloid24/system_design_2/internal/analysis/domain"
)

type AnalyzeSubmissionInput struct {
	SubmissionID string
	AssignmentID string
	ArtifactID   string
	OriginalName string
}

type AnalysisResult struct {
	Report  domain.BuildReport
	Created bool
}

func (s *Service) AnalyzeSubmission(ctx context.Context, in AnalyzeSubmissionInput) (AnalysisResult, error) {
	in.SubmissionID = strings.TrimSpace(in.SubmissionID)
	in.AssignmentID = strings.TrimSpace(in.AssignmentID)
	in.ArtifactID = strings.TrimSpace(in.ArtifactID)
	switch {
	case in.SubmissionID == "":
		return AnalysisResult{}, domain.ErrMissingSubmissionID
	case in.AssignmentID == "":
		return AnalysisResult{}, domain.ErrMissingAssignmentID
	case in.ArtifactID == "":
		return AnalysisResult{}, domain.ErrMissingArtifactID
	case strings.TrimSpace(in.OriginalName) == "":
		return AnalysisResult{}, domain.ErrMissingFileName
	}

	report, err := s.reports.GetBySubmissionID(ctx, in.SubmissionID)
	if err == nil {
		return AnalysisResult{Report: report}, nil
	}
	if !errors.Is(err, domain.ErrReportNotFound) {
		return AnalysisResult{}, fmt.Errorf("look up report: %w", err)
	}

	data, err := s.artifacts.GetArtifact(ctx, in.ArtifactID)
	if err != nil {
		return AnalysisResult{}, fmt.Errorf("fetch artifact: %w", err)
	}
	checks := domain.CheckFile(in.OriginalName, data, s.archives)
	report = domain.NewBuildReport(in.SubmissionID, in.AssignmentID, checks)
	created, err := s.reports.CreateIfAbsent(ctx, report)
	if err != nil {
		return AnalysisResult{}, fmt.Errorf("save report: %w", err)
	}
	if !created {
		// Another request completed while we were fetching or checking the file.
		report, err = s.reports.GetBySubmissionID(ctx, in.SubmissionID)
		if err != nil {
			return AnalysisResult{}, fmt.Errorf("load concurrent report: %w", err)
		}
	}
	return AnalysisResult{Report: report, Created: created}, nil
}
