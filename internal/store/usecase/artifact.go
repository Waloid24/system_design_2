package usecase

import (
	"context"
	"fmt"
	"io"

	"github.com/Waloid24/system_design_2/internal/store/domain"
)

// GetArtifact returns the metadata and a stream that the caller must close.
func (s *Service) GetArtifact(ctx context.Context, id string) (domain.Artifact, io.ReadCloser, error) {
	artifact, err := s.repo.GetArtifact(ctx, id)
	if err != nil {
		return domain.Artifact{}, nil, err
	}
	file, err := s.storage.Open(ctx, artifact.ID)
	if err != nil {
		return domain.Artifact{}, nil, fmt.Errorf("open artifact: %w", err)
	}
	return artifact, file, nil
}
