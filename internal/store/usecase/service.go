package usecase

type Service struct {
	repo    SubmissionRepository
	storage ArtifactStorage
}

func NewService(repo SubmissionRepository, storage ArtifactStorage) *Service {
	return &Service{repo: repo, storage: storage}
}
