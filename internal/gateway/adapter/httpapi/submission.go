package httpapi

import (
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/Waloid24/system_design_2/internal/gateway/adapter/dto"
	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

func (h *handler) submit(w http.ResponseWriter, r *http.Request) {
	file, name, ok := httpx.ReadUpload(w, r, h.maxFileSize)
	if !ok {
		return
	}
	defer file.Close()
	upload := usecase.Upload{
		StudentID:    strings.TrimSpace(r.PostForm.Get("student_id")),
		AssignmentID: strings.TrimSpace(r.PostForm.Get("assignment_id")),
		FileName:     name,
		File:         file,
	}
	if upload.StudentID == "" || upload.AssignmentID == "" || strings.TrimSpace(name) == "" {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_SUBMISSION", "student_id, assignment_id and file name are required")
		return
	}
	sub, report, err := h.service.SubmitWork(r.Context(), upload)
	if err != nil {
		writeFailure(w, r, err, sub)
		return
	}
	w.Header().Set("Location", "/api/v1/submissions/"+url.PathEscape(sub.ID))
	httpx.WriteJSON(w, http.StatusCreated, map[string]any{
		"submission": dto.Submission(sub),
		"report":     dto.ReportResponse(report),
	})
}

func (h *handler) submission(w http.ResponseWriter, r *http.Request) {
	details, err := h.service.GetSubmission(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dto.Details{
		Submission: dto.Submission(details.Submission),
		Artifact:   dto.Artifact(details.Artifact),
	})
}

func (h *handler) download(w http.ResponseWriter, r *http.Request) {
	file, err := h.service.GetArtifact(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Data)))
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": file.FileName}))
	if r.Method != http.MethodHead {
		w.Write(file.Data)
	}
}
