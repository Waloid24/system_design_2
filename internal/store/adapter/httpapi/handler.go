package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"mime/multipart"
	"net/http"
	"strconv"

	"github.com/Waloid24/system_design_2/internal/platform/httpx"
	"github.com/Waloid24/system_design_2/internal/store/domain"
	"github.com/Waloid24/system_design_2/internal/store/usecase"
)

type handler struct {
	service     *usecase.Service
	maxFileSize int64
}

func (h *handler) createSubmission(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		httpx.WriteError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "expected multipart/form-data")
		return
	}

	// Bound the entire request separately so multipart headers do not count as file bytes.
	const formOverhead = 64 << 10
	r.Body = http.MaxBytesReader(w, r.Body, h.maxFileSize+formOverhead)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var limitErr *http.MaxBytesError
		if errors.As(err, &limitErr) || errors.Is(err, multipart.ErrMessageTooLarge) {
			writeTooLarge(w)
		} else {
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_MULTIPART", "invalid multipart form")
		}
		return
	}
	defer r.MultipartForm.RemoveAll()

	files := r.MultipartForm.File["file"]
	if len(files) != 1 || len(r.MultipartForm.File) != 1 {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_FILE", "expected exactly one file in field file")
		return
	}
	header := files[0]
	if header.Size > h.maxFileSize {
		writeTooLarge(w)
		return
	}
	file, err := header.Open()
	if err != nil {
		writeError(w, err)
		return
	}
	defer file.Close()

	details, err := h.service.CreateSubmission(r.Context(), usecase.CreateSubmissionInput{
		StudentID:    r.PostForm.Get("student_id"),
		AssignmentID: r.PostForm.Get("assignment_id"),
		FileName:     header.Filename,
		File:         file,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Location", "/submissions/"+details.Submission.ID)
	httpx.WriteJSON(w, http.StatusCreated, detailsResponse(details))
}

func (h *handler) getSubmission(w http.ResponseWriter, r *http.Request) {
	details, err := h.service.GetSubmission(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, detailsResponse(details))
}

func (h *handler) listSubmissions(w http.ResponseWriter, r *http.Request) {
	submissions, err := h.service.ListAssignmentSubmissions(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	result := make([]submissionDTO, len(submissions))
	for i, submission := range submissions {
		result[i] = submissionResponse(submission)
	}
	httpx.WriteJSON(w, http.StatusOK, result)
}

func (h *handler) getArtifact(w http.ResponseWriter, r *http.Request) {
	meta, file, err := h.service.GetArtifact(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	defer file.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.FormatInt(meta.SizeBytes, 10))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": meta.OriginalName}))
	if r.Method == http.MethodHead {
		return
	}
	if _, err := io.Copy(w, file); err != nil {
		slog.Error("stream artifact", "id", meta.ID, "error", err)
	}
}

func writeTooLarge(w http.ResponseWriter) {
	httpx.WriteError(w, http.StatusRequestEntityTooLarge, "UPLOAD_TOO_LARGE", "upload exceeds size limit")
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrMissingStudentID), errors.Is(err, domain.ErrMissingAssignmentID),
		errors.Is(err, domain.ErrMissingFileName), errors.Is(err, domain.ErrMissingFile):
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_SUBMISSION", err.Error())
	case errors.Is(err, domain.ErrSubmissionNotFound):
		httpx.WriteError(w, http.StatusNotFound, "SUBMISSION_NOT_FOUND", domain.ErrSubmissionNotFound.Error())
	case errors.Is(err, domain.ErrArtifactNotFound):
		httpx.WriteError(w, http.StatusNotFound, "ARTIFACT_NOT_FOUND", domain.ErrArtifactNotFound.Error())
	default:
		slog.Error("store request failed", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}
