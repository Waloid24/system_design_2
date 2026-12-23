package usecase

import "context"

type Service struct {
	store    Store
	analysis Analysis
}

func NewService(store Store, analysis Analysis) *Service {
	return &Service{store: store, analysis: analysis}
}

// SubmitWork returns the saved submission even if analysis fails.
func (s *Service) SubmitWork(ctx context.Context, upload Upload) (Submission, Report, error) {
	details, err := s.store.CreateSubmission(ctx, upload)
	if err != nil {
		return Submission{}, Report{}, err
	}
	report, err := s.analysis.Analyze(ctx, details)
	return details.Submission, report, err
}

func (s *Service) GetSubmission(ctx context.Context, id string) (Details, error) {
	return s.store.GetSubmission(ctx, id)
}

func (s *Service) GetArtifact(ctx context.Context, id string) (Download, error) {
	return s.store.GetArtifact(ctx, id)
}

func (s *Service) RetryAnalysis(ctx context.Context, id string) (Report, error) {
	details, err := s.store.GetSubmission(ctx, id)
	if err != nil {
		return Report{}, err
	}
	return s.analysis.Analyze(ctx, details)
}
