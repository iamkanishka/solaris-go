package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"

	"github.com/iamkanishka/solaris-go/pkg/telemetry"
)

// TokenProvider is the interface used by the HTTP client to obtain Bearer tokens.
type TokenProvider interface {
	Get(ctx context.Context) (string, error)
}

var retryableStatuses = map[int]bool{
	429: true,
	500: true,
	502: true,
	503: true,
	504: true,
}

var mutatingMethods = map[string]bool{
	http.MethodPost:  true,
	http.MethodPut:   true,
	http.MethodPatch: true,
}

// HTTPClient is the internal transport layer used by all domain services.
// It handles auth, retries, idempotency keys, tracing, and URL building.
type HTTPClient struct {
	cfg    Config
	tokens TokenProvider
	tracer telemetry.Tracer
}

// NewClient creates an HTTPClient from a validated, defaulted Config.
func NewClient(cfg Config, tokens TokenProvider) *HTTPClient {
	tr := cfg.Tracer
	if tr == nil {
		tr = telemetry.Noop{}
	}
	return &HTTPClient{cfg: cfg, tokens: tokens, tracer: tr}
}

// Do is the single gateway for all API calls.
func (c *HTTPClient) Do(ctx context.Context, method, path string, body, out interface{}, opts *RequestOptions) error {
	spanCtx, endSpan := c.tracer.StartSpan(ctx, "solaris."+method+" "+path)
	defer endSpan()

	var lastErr error
	for attempt := 0; attempt <= c.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			wait := backoffDuration(attempt - 1)
			select {
			case <-ctx.Done():
				return ErrorNetwork(ctx.Err())
			case <-time.After(wait):
			}
		}

		err := c.doOnce(spanCtx, method, path, body, out, opts)
		if err == nil {
			return nil
		}

		lastErr = err
		var sErr *SolarisError
		if errors.As(err, &sErr) && retryableStatuses[sErr.Status] {
			continue
		}
		return err
	}
	return lastErr
}

func (c *HTTPClient) doOnce(ctx context.Context, method, path string, body, out interface{}, opts *RequestOptions) error {
	if opts == nil {
		opts = &RequestOptions{}
	}

	token, err := c.tokens.Get(ctx)
	if err != nil {
		return err
	}

	var reqBody io.Reader
	var contentType string
	if body != nil {
		data, encErr := json.Marshal(body)
		if encErr != nil {
			return ErrorInvalidParams("failed to encode request body: " + encErr.Error())
		}
		reqBody = bytes.NewReader(data)
		contentType = "application/json"
	}

	req, err := http.NewRequestWithContext(ctx, method, c.buildURL(path, opts.Query), reqBody)
	if err != nil {
		return ErrorNetwork(err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if mutatingMethods[method] {
		key := opts.IdempotencyKey
		if key == "" {
			key = generateIdempotencyKey()
		}
		req.Header.Set("Idempotency-Key", key)
	}
	apiVersion := opts.APIVersion
	if apiVersion == "" {
		apiVersion = c.cfg.DefaultAPIVersion
	}
	if apiVersion != "" {
		req.Header.Set("Solaris-Version", apiVersion)
	}

	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ErrorTimeout()
		}
		return ErrorNetwork(err)
	}
	defer resp.Body.Close()

	respBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return ErrorNetwork(readErr)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ErrorFromResponse(resp.StatusCode, respBody, resp.Header)
	}
	if resp.StatusCode == http.StatusNoContent || len(respBody) == 0 {
		return nil
	}
	if out != nil {
		if decErr := json.Unmarshal(respBody, out); decErr != nil {
			return &SolarisError{
				Code:    ErrorCodeUnknown,
				Message: fmt.Sprintf("failed to decode response: %v", decErr),
			}
		}
	}
	return nil
}

// Upload sends a multipart/form-data request.
func (c *HTTPClient) Upload(ctx context.Context, path string, fields map[string]string, fileField, filename, contentType string, fileData []byte, out interface{}) error {
	token, err := c.tokens.Get(ctx)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)

	for k, v := range fields {
		if wErr := mw.WriteField(k, v); wErr != nil {
			return ErrorInvalidParams("failed to write multipart field: " + wErr.Error())
		}
	}

	h := textproto.MIMEHeader{}
	// Use %q-style quoting via Sprintf with explicit escaping for MIME headers.
	h.Set("Content-Disposition", fmt.Sprintf("form-data; name=%q; filename=%q", fileField, filename))
	h.Set("Content-Type", contentType)
	fw, err := mw.CreatePart(h)
	if err != nil {
		return ErrorInvalidParams("failed to create multipart part: " + err.Error())
	}
	if _, err = fw.Write(fileData); err != nil {
		return ErrorInvalidParams("failed to write file data: " + err.Error())
	}
	mw.Close()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.buildURL(path, nil), &buf)
	if err != nil {
		return ErrorNetwork(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	req.Header.Set("Idempotency-Key", generateIdempotencyKey())

	resp, err := c.cfg.HTTPClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ErrorTimeout()
		}
		return ErrorNetwork(err)
	}
	defer resp.Body.Close()

	respBody, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return ErrorNetwork(readErr)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ErrorFromResponse(resp.StatusCode, respBody, resp.Header)
	}
	if out != nil && len(respBody) > 0 {
		return json.Unmarshal(respBody, out)
	}
	return nil
}

// ── Convenience wrappers ──────────────────────────────────────────────────────

// Get issues a GET request.
func (c *HTTPClient) Get(ctx context.Context, path string, out interface{}, opts *RequestOptions) error {
	return c.Do(ctx, http.MethodGet, path, nil, out, opts)
}

// Post issues a POST request.
func (c *HTTPClient) Post(ctx context.Context, path string, body, out interface{}, opts *RequestOptions) error {
	return c.Do(ctx, http.MethodPost, path, body, out, opts)
}

// Patch issues a PATCH request.
func (c *HTTPClient) Patch(ctx context.Context, path string, body, out interface{}, opts *RequestOptions) error {
	return c.Do(ctx, http.MethodPatch, path, body, out, opts)
}

// Put issues a PUT request.
func (c *HTTPClient) Put(ctx context.Context, path string, body, out interface{}, opts *RequestOptions) error {
	return c.Do(ctx, http.MethodPut, path, body, out, opts)
}

// Delete issues a DELETE request.
func (c *HTTPClient) Delete(ctx context.Context, path string, opts *RequestOptions) error {
	return c.Do(ctx, http.MethodDelete, path, nil, nil, opts)
}

// ListPage issues a GET request with query parameters for paginated endpoints.
func (c *HTTPClient) ListPage(ctx context.Context, path string, query map[string]string, out interface{}) error {
	return c.Get(ctx, path, out, &RequestOptions{Query: query})
}

// BaseURL returns the resolved base URL of this client.
func (c *HTTPClient) BaseURL() string { return c.cfg.BaseURL }

// ── URL construction ──────────────────────────────────────────────────────────

func (c *HTTPClient) buildURL(path string, query map[string]string) string {
	base := strings.TrimRight(c.cfg.BaseURL, "/") + path
	if len(query) == 0 {
		return base
	}
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	q := u.Query()
	for k, v := range query {
		if v != "" {
			q.Set(k, v)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func backoffDuration(attempt int) time.Duration {
	base := math.Pow(2, float64(attempt)) * 500
	jitter := rand.Float64() * 200
	ms := time.Duration(base+jitter) * time.Millisecond

	if ms > 10*time.Second {
		ms = 10 * time.Second
	}

	return ms
}

func generateIdempotencyKey() string {
	b := make([]byte, 16)
	for i := range b {
		b[i] = byte(rand.Uint32())
	}
	return fmt.Sprintf("%x", b)
}

// Itoa converts an int to its decimal string representation.
func Itoa(n int) string { return fmt.Sprintf("%d", n) }
