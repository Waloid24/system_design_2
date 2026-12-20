package usecase_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Waloid24/system_design_2/internal/store/domain"
	"github.com/Waloid24/system_design_2/internal/store/usecase"
)

type repository struct {
	records   []usecase.SubmissionDetails
	createErr error
}

func (r *repository) Create(_ context.Context, details usecase.SubmissionDetails) error {
	if r.createErr != nil {
		return r.createErr
	}
	r.records = append(r.records, details)
	return nil
}

func (r *repository) GetSubmission(_ context.Context, id string) (usecase.SubmissionDetails, error) {
	for _, record := range r.records {
		if record.Submission.ID == id {
			return record, nil
		}
	}
	return usecase.SubmissionDetails{}, domain.ErrSubmissionNotFound
}

func (r *repository) ListByAssignment(_ context.Context, id string) ([]domain.Submission, error) {
	var result []domain.Submission
	for _, record := range r.records {
		if record.Submission.AssignmentID == id {
			result = append(result, record.Submission)
		}
	}
	return result, nil
}

func (r *repository) GetArtifact(_ context.Context, id string) (domain.Artifact, error) {
	for _, record := range r.records {
		if record.Artifact.ID == id {
			return record.Artifact, nil
		}
	}
	return domain.Artifact{}, domain.ErrArtifactNotFound
}

type storage struct {
	files     map[string][]byte
	saveErr   error
	deleteErr error
}

func (s *storage) Save(_ context.Context, id string, src io.Reader) (int64, error) {
	if s.saveErr != nil {
		return 0, s.saveErr
	}
	data, err := io.ReadAll(src)
	if err != nil {
		return 0, err
	}
	s.files[id] = data
	return int64(len(data)), nil
}

func (s *storage) Open(_ context.Context, id string) (io.ReadCloser, error) {
	data, ok := s.files[id]
	if !ok {
		return nil, domain.ErrArtifactNotFound
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

func (s *storage) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.files, id)
	return nil
}

func input(content string) usecase.CreateSubmissionInput {
	return usecase.CreateSubmissionInput{
		StudentID:    "ivanov",
		AssignmentID: "hw-2",
		FileName:     "work.txt",
		File:         strings.NewReader(content),
	}
}

func TestSubmissionAttempts(t *testing.T) {
	ctx := context.Background()
	svc := usecase.NewService(&repository{}, &storage{files: make(map[string][]byte)})
	first, err := svc.CreateSubmission(ctx, input("work"))
	if err != nil {
		t.Fatal(err)
	}
	sub, art := first.Submission, first.Artifact
	if sub.ID == "" || art.ID == "" || sub.ID == art.ID || sub.ArtifactID != art.ID {
		t.Fatalf("invalid submission and artifact IDs: %+v", first)
	}
	if sub.StudentID != "ivanov" || sub.AssignmentID != "hw-2" || sub.SubmittedAt.IsZero() ||
		art.OriginalName != "work.txt" || art.SizeBytes != 4 || art.CreatedAt.IsZero() {
		t.Fatalf("unexpected metadata: %+v", first)
	}

	// Empty files are registered too; validation of content belongs to Analysis.
	second, err := svc.CreateSubmission(ctx, input(""))
	if err != nil {
		t.Fatal(err)
	}
	if second.Submission.ID == sub.ID || second.Artifact.ID == art.ID || second.Artifact.SizeBytes != 0 {
		t.Fatalf("invalid second attempt: %+v", second)
	}
	got, err := svc.GetSubmission(ctx, sub.ID)
	if err != nil || got != first {
		t.Fatalf("first attempt: %+v, %v", got, err)
	}
	list, err := svc.ListAssignmentSubmissions(ctx, "hw-2")
	if err != nil || len(list) != 2 {
		t.Fatalf("attempts: %+v, %v", list, err)
	}
	meta, file, err := svc.GetArtifact(ctx, sub.ArtifactID)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil || meta != art || string(data) != "work" {
		t.Fatalf("first artifact: %+v, %q, %v", meta, data, err)
	}
}

func TestInvalidSubmission(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*usecase.CreateSubmissionInput)
		want error
	}{
		{"student", func(i *usecase.CreateSubmissionInput) { i.StudentID = " " }, domain.ErrMissingStudentID},
		{"assignment", func(i *usecase.CreateSubmissionInput) { i.AssignmentID = "" }, domain.ErrMissingAssignmentID},
		{"filename", func(i *usecase.CreateSubmissionInput) { i.FileName = " " }, domain.ErrMissingFileName},
		{"file", func(i *usecase.CreateSubmissionInput) { i.File = nil }, domain.ErrMissingFile},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := input("work")
			tc.edit(&in)
			repo := &repository{}
			store := &storage{files: make(map[string][]byte)}
			_, err := usecase.NewService(repo, store).CreateSubmission(context.Background(), in)
			if !errors.Is(err, tc.want) || len(store.files) != 0 || len(repo.records) != 0 {
				t.Fatalf("expected %v and no writes, got %v, %+v, %+v", tc.want, err, store, repo)
			}
		})
	}
}

func TestStorageFailure(t *testing.T) {
	failure := errors.New("disk full")
	repo := &repository{}
	svc := usecase.NewService(repo, &storage{saveErr: failure})
	_, err := svc.CreateSubmission(context.Background(), input("work"))
	if !errors.Is(err, failure) || len(repo.records) != 0 {
		t.Fatalf("expected storage error without registration, got %v, %+v", err, repo.records)
	}
}

func TestRegistrationFailure(t *testing.T) {
	failure := errors.New("database unavailable")
	repo := &repository{createErr: failure}
	store := &storage{files: make(map[string][]byte)}
	svc := usecase.NewService(repo, store)
	_, err := svc.CreateSubmission(context.Background(), input("work"))
	if !errors.Is(err, failure) || len(store.files) != 0 {
		t.Fatalf("expected rollback, got %v, %+v", err, store.files)
	}

	store.deleteErr = errors.New("cleanup failed")
	_, err = svc.CreateSubmission(context.Background(), input("work"))
	if !errors.Is(err, failure) || !errors.Is(err, store.deleteErr) {
		t.Fatalf("expected both errors, got %v", err)
	}
}

func TestNotFound(t *testing.T) {
	svc := usecase.NewService(&repository{}, &storage{})
	ctx := context.Background()
	if _, err := svc.GetSubmission(ctx, "missing"); !errors.Is(err, domain.ErrSubmissionNotFound) {
		t.Fatalf("unexpected submission error: %v", err)
	}
	if _, _, err := svc.GetArtifact(ctx, "missing"); !errors.Is(err, domain.ErrArtifactNotFound) {
		t.Fatalf("unexpected artifact error: %v", err)
	}
}
