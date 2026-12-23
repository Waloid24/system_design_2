package filesystem

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/Waloid24/system_design_2/internal/store/domain"
)

type Storage struct {
	dir string
}

func NewStorage(dir string) (*Storage, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create artifact directory: %w", err)
	}
	return &Storage{dir: dir}, nil
}

func (s *Storage) path(id string) (string, error) {
	if len(id) != 36 || uuid.Validate(id) != nil {
		return "", domain.ErrArtifactNotFound
	}
	return filepath.Join(s.dir, id), nil
}

func (s *Storage) Save(ctx context.Context, id string, src io.Reader) (int64, error) {
	path, err := s.path(id)
	if err != nil {
		return 0, err
	}
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return 0, err
	}
	defer os.Remove(tmp.Name())

	n, copyErr := io.Copy(tmp, contextReader{ctx, src})
	if err := errors.Join(copyErr, tmp.Close(), ctx.Err()); err != nil {
		return 0, err
	}
	// Publish only complete uploads, without replacing an existing artifact.
	if err := os.Link(tmp.Name(), path); err != nil {
		return 0, err
	}
	return n, nil
}

func (s *Storage) Open(ctx context.Context, id string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	path, err := s.path(id)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, domain.ErrArtifactNotFound
	}
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (s *Storage) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	path, err := s.path(id)
	if err != nil {
		return err
	}
	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return domain.ErrArtifactNotFound
	}
	return err
}

type contextReader struct {
	ctx context.Context
	src io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.src.Read(p)
}
