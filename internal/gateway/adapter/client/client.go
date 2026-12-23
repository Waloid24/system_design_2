package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/Waloid24/system_design_2/internal/gateway/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

type upstream struct {
	name string
	base string
}

// Error keeps the diagnostic cause separate from the public error message.
type Error struct {
	Status  int
	Code    string
	Message string
	Cause   error
}

func (e *Error) Error() string { return fmt.Sprintf("%s: %v", e.Code, e.Cause) }
func (e *Error) Unwrap() error { return e.Cause }

func (u upstream) failure(status int, cause error) error {
	if errors.Is(cause, context.DeadlineExceeded) {
		status = http.StatusGatewayTimeout
	}
	switch status {
	case http.StatusGatewayTimeout:
		return &Error{status, u.name + "_TIMEOUT", u.name + " request timed out", cause}
	case http.StatusServiceUnavailable:
		return &Error{status, u.name + "_UNAVAILABLE", u.name + " is unavailable", cause}
	default:
		return &Error{http.StatusBadGateway, "INVALID_" + u.name + "_RESPONSE", "invalid response from " + u.name, cause}
	}
}

func (u upstream) invalid() error {
	return u.failure(http.StatusBadGateway, errors.New("inconsistent response data"))
}

func (u upstream) responseError(resp *http.Response) error {
	cause := errors.New(resp.Status)
	var body struct {
		Error struct{ Code, Message string }
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&body); err != nil {
		return u.failure(resp.StatusCode, err)
	}
	code := body.Error.Code
	switch resp.StatusCode {
	case http.StatusNotFound:
		if u.name == "ANALYSIS" && code == "REPORT_NOT_FOUND" {
			return usecase.ErrReportNotFound
		}
		if code == "SUBMISSION_NOT_FOUND" || code == "ARTIFACT_NOT_FOUND" {
			return &Error{resp.StatusCode, code, body.Error.Message, cause}
		}
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge, http.StatusUnsupportedMediaType:
		if u.name == "STORE" && code != "" {
			return &Error{resp.StatusCode, code, body.Error.Message, cause}
		}
	case http.StatusServiceUnavailable, http.StatusGatewayTimeout, http.StatusBadGateway:
		// Analysis may itself be reporting a failed download from Store.
		if u.name == "ANALYSIS" && (code == "STORE_UNAVAILABLE" || code == "STORE_TIMEOUT" || code == "INVALID_STORE_RESPONSE") {
			return &Error{resp.StatusCode, code, body.Error.Message, cause}
		}
	}
	return u.failure(resp.StatusCode, cause)
}

func (u upstream) request(ctx context.Context, method, path, contentType string, body io.Reader, timeout time.Duration) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(u.base, "/")+path, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("X-Request-ID", httpx.RequestID(ctx))
	// All calls share the default transport's connection pool.
	c := http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := c.Do(req)
	if err != nil {
		return nil, u.failure(http.StatusServiceUnavailable, err)
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		defer resp.Body.Close()
		return nil, u.responseError(resp)
	}
	return resp, nil
}

func (u upstream) json(ctx context.Context, method, path, contentType string, body io.Reader, timeout time.Duration, dest any) error {
	resp, err := u.request(ctx, method, path, contentType, body, timeout)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		return u.invalid()
	}
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(dest); err != nil {
		return u.failure(http.StatusBadGateway, err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return u.failure(http.StatusBadGateway, err)
	}
	return nil
}

func (u upstream) get(ctx context.Context, path string, dest any) error {
	return u.json(ctx, http.MethodGet, path, "", nil, 3*time.Second, dest)
}
