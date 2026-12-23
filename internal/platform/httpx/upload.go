package httpx

import (
	"errors"
	"mime"
	"mime/multipart"
	"net/http"
	"strings"
)

// ReadUpload validates the shared multipart contract and writes the error response on failure.
// The caller must close the returned file. net/http removes temporary form files after the request.
func ReadUpload(w http.ResponseWriter, r *http.Request, maxFileSize int64) (multipart.File, string, bool) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/form-data" {
		WriteError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "expected multipart/form-data")
		return nil, "", false
	}
	const formOverhead = 64 << 10
	r.Body = http.MaxBytesReader(w, r.Body, maxFileSize+formOverhead)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var limitErr *http.MaxBytesError
		if errors.As(err, &limitErr) || errors.Is(err, multipart.ErrMessageTooLarge) {
			writeTooLarge(w)
		} else {
			WriteError(w, http.StatusBadRequest, "INVALID_MULTIPART", "invalid multipart form")
		}
		return nil, "", false
	}
	files := r.MultipartForm.File["file"]
	if len(files) != 1 || len(r.MultipartForm.File) != 1 || strings.ContainsAny(files[0].Filename, "\r\n") {
		WriteError(w, http.StatusBadRequest, "INVALID_FILE", "expected exactly one file in field file")
		return nil, "", false
	}
	if files[0].Size > maxFileSize {
		writeTooLarge(w)
		return nil, "", false
	}
	file, err := files[0].Open()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "cannot open uploaded file")
		return nil, "", false
	}
	return file, files[0].Filename, true
}

func writeTooLarge(w http.ResponseWriter) {
	WriteError(w, http.StatusRequestEntityTooLarge, "UPLOAD_TOO_LARGE", "upload exceeds size limit")
}
