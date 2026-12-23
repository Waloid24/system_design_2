package storeclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Waloid24/system_design_2/internal/analysis/usecase"
	"github.com/Waloid24/system_design_2/internal/platform/httpx"
)

type Client struct {
	baseURL     string
	http        *http.Client
	maxFileSize int64
}

func New(baseURL string, maxFileSize int64) *Client {
	return &Client{
		baseURL:     strings.TrimRight(baseURL, "/"),
		maxFileSize: maxFileSize,
		http: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) GetArtifact(ctx context.Context, id string) ([]byte, error) {
	endpoint := c.baseURL + "/artifacts/" + url.PathEscape(id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Request-ID", httpx.RequestID(ctx))
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, requestError(err, usecase.ErrStoreUnavailable)
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusNotFound:
		return nil, usecase.ErrArtifactNotFound
	case http.StatusServiceUnavailable:
		return nil, usecase.ErrStoreUnavailable
	case http.StatusGatewayTimeout:
		return nil, usecase.ErrStoreTimeout
	case http.StatusOK:
		// Only a binary response can be passed to the analyzer.
	default:
		return nil, fmt.Errorf("%w: HTTP %d", usecase.ErrStoreResponse, resp.StatusCode)
	}
	mediaType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/octet-stream" || resp.ContentLength > c.maxFileSize {
		return nil, usecase.ErrStoreResponse
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, c.maxFileSize+1))
	if err != nil {
		return nil, requestError(err, usecase.ErrStoreResponse)
	}
	if int64(len(data)) > c.maxFileSize {
		return nil, fmt.Errorf("%w: artifact exceeds size limit", usecase.ErrStoreResponse)
	}
	return data, nil
}

func requestError(err, fallback error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", usecase.ErrStoreTimeout, err)
	}
	return fmt.Errorf("%w: %w", fallback, err)
}
