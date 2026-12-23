package client

import (
	"bytes"
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"time"

	"github.com/Waloid24/system_design_2/internal/gateway/adapter/dto"
	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
)

type Store struct {
	upstream
	maxFileSize int64
}

func NewStore(baseURL string, maxFileSize int64) *Store {
	return &Store{upstream{"STORE", baseURL}, maxFileSize}
}

func (s *Store) CreateSubmission(ctx context.Context, upload usecase.Upload) (usecase.Details, error) {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("student_id", upload.StudentID); err != nil {
		return usecase.Details{}, err
	}
	if err := form.WriteField("assignment_id", upload.AssignmentID); err != nil {
		return usecase.Details{}, err
	}
	file, err := form.CreateFormFile("file", upload.FileName)
	if err != nil {
		return usecase.Details{}, err
	}
	if _, err := io.Copy(file, upload.File); err != nil {
		return usecase.Details{}, err
	}
	if err := form.Close(); err != nil {
		return usecase.Details{}, err
	}
	var d dto.Details
	if err := s.json(ctx, http.MethodPost, "/submissions", form.FormDataContentType(), &body, 10*time.Second, &d); err != nil {
		return usecase.Details{}, err
	}
	if d.Submission.AssignmentID != upload.AssignmentID || d.Submission.StudentID != upload.StudentID {
		return usecase.Details{}, s.invalid()
	}
	return s.details(d)
}

func (s *Store) GetSubmission(ctx context.Context, id string) (usecase.Details, error) {
	var d dto.Details
	if err := s.get(ctx, "/submissions/"+url.PathEscape(id), &d); err != nil {
		return usecase.Details{}, err
	}
	if d.Submission.ID != id {
		return usecase.Details{}, s.invalid()
	}
	return s.details(d)
}

func (s *Store) details(d dto.Details) (usecase.Details, error) {
	if d.Submission.ID == "" || d.Submission.AssignmentID == "" || d.Artifact.ID == "" ||
		d.Submission.ArtifactID != d.Artifact.ID || d.Artifact.OriginalName == "" {
		return usecase.Details{}, s.invalid()
	}
	return usecase.Details{Submission: usecase.Submission(d.Submission), Artifact: usecase.Artifact(d.Artifact)}, nil
}

func (s *Store) ListSubmissions(ctx context.Context, id string) ([]usecase.Submission, error) {
	var list []dto.Submission
	if err := s.get(ctx, "/assignments/"+url.PathEscape(id)+"/submissions", &list); err != nil {
		return nil, err
	}
	if list == nil {
		return nil, s.invalid()
	}
	result := make([]usecase.Submission, len(list))
	for i, sub := range list {
		if sub.ID == "" || sub.StudentID == "" || sub.AssignmentID != id {
			return nil, s.invalid()
		}
		result[i] = usecase.Submission(sub)
	}
	return result, nil
}

func (s *Store) GetArtifact(ctx context.Context, id string) (usecase.Download, error) {
	resp, err := s.request(ctx, http.MethodGet, "/artifacts/"+url.PathEscape(id), "", nil, 10*time.Second)
	if err != nil {
		return usecase.Download{}, err
	}
	defer resp.Body.Close()
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if mediaType != "application/octet-stream" || resp.ContentLength > s.maxFileSize {
		return usecase.Download{}, s.invalid()
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, s.maxFileSize+1))
	if err != nil {
		return usecase.Download{}, s.failure(http.StatusBadGateway, err)
	}
	if int64(len(data)) > s.maxFileSize {
		return usecase.Download{}, s.invalid()
	}
	_, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Disposition"))
	return usecase.Download{FileName: params["filename"], Data: data}, nil
}
