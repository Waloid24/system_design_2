package usecase

import (
	"context"
	"errors"
)

// A nil report with no error means the submission exists but has no report yet.
func (s *Service) GetReport(ctx context.Context, id string) (*Report, error) {
	report, err := s.analysis.GetReport(ctx, id)
	if errors.Is(err, ErrReportNotFound) {
		_, err = s.store.GetSubmission(ctx, id)
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	return &report, nil
}

type Summary struct {
	Total       int
	Passed      int
	Failed      int
	NotAnalyzed int
}

type Attempt struct {
	Submission
	Status  string
	Success *bool
}

func (s *Service) AssignmentSummary(ctx context.Context, id string) (Summary, []Attempt, error) {
	submissions, err := s.store.ListSubmissions(ctx, id)
	if err != nil {
		return Summary{}, nil, err
	}
	reports, err := s.analysis.ListReports(ctx, id)
	if err != nil {
		return Summary{}, nil, err
	}
	bySubmission := make(map[string]Report, len(reports))
	for _, report := range reports {
		bySubmission[report.SubmissionID] = report
	}
	summary := Summary{Total: len(submissions)}
	attempts := make([]Attempt, 0, len(submissions))
	for _, submission := range submissions {
		attempt := Attempt{Submission: submission, Status: NotAnalyzed}
		if report, ok := bySubmission[submission.ID]; ok {
			attempt.Status = report.Status
			attempt.Success = &report.Success
			if report.Success {
				summary.Passed++
			} else {
				summary.Failed++
			}
		} else {
			summary.NotAnalyzed++
		}
		attempts = append(attempts, attempt)
	}
	return summary, attempts, nil
}
