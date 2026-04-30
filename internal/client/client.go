// Package client provides an HTTP client for the Riverside API with
// authentication, retry handling, and API error parsing.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

const (
	// DefaultBaseURL is the base URL for the Riverside Business API v3.
	DefaultBaseURL = "https://platform.riverside.fm/api/v3"

	// DefaultTimeout is the default total request budget for JSON API calls.
	DefaultTimeout = 30 * time.Second

	// DefaultDownloadTimeout is the default total request budget for media and
	// transcript downloads.
	DefaultDownloadTimeout = 30 * time.Minute

	maxRetries = 5
)

var initialBackoffValue = 2 * time.Second
var maxTotalDuration = DefaultTimeout
var maxDownloadDuration = DefaultDownloadTimeout

// Client is an HTTP client for the Riverside API.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
	verbose    bool
}

// Option configures a Client.
type Option func(*Client)

// WithBaseURL sets a custom base URL, useful for tests.
func WithBaseURL(url string) Option {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.httpClient = hc
	}
}

// WithVerbose enables verbose request/response logging to stderr.
func WithVerbose(v bool) Option {
	return func(c *Client) {
		c.verbose = v
	}
}

// New creates a new Riverside API client.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		baseURL: DefaultBaseURL,
		apiKey:  apiKey,
		// Per-command budgets are enforced with request contexts in do().
		// Leaving Client.Timeout unset lets downloads use a larger budget
		// without making ordinary JSON calls wait longer.
		httpClient: &http.Client{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// APIError represents an error response from the Riverside API.
type APIError struct {
	StatusCode int
	Message    string
	Code       string
	Body       string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		if e.Code != "" {
			return fmt.Sprintf("api error (status %d, code %s): %s", e.StatusCode, e.Code, e.Message)
		}
		return fmt.Sprintf("api error (status %d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("api error (status %d): %s", e.StatusCode, e.Body)
}

type apiErrorResponse struct {
	Error interface{} `json:"error"`
	// Riverside examples use message/statusCode/errors for validation errors.
	Message string `json:"message"`
	Code    string `json:"code"`
	Errors  []struct {
		Field   string `json:"field"`
		Message string `json:"message"`
	} `json:"errors"`
}

// Get performs a GET request to the given path with optional query parameters.
func (c *Client) Get(path string, query url.Values) ([]byte, error) {
	req, err := c.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	return c.do(req, maxTotalDuration)
}

// Download performs a GET request for a binary/text download endpoint.
func (c *Client) Download(path string, query url.Values) ([]byte, error) {
	req, err := c.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "*/*")
	return c.do(req, maxDownloadDuration)
}

// Post performs a POST request to the given path with a JSON body.
func (c *Client) Post(path string, body interface{}) ([]byte, error) {
	return c.doJSON(http.MethodPost, path, body)
}

// Delete performs a DELETE request to the given path.
func (c *Client) Delete(path string) ([]byte, error) {
	req, err := c.newRequest(http.MethodDelete, path, nil, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	return c.do(req, maxTotalDuration)
}

func (c *Client) doJSON(method, path string, body interface{}) ([]byte, error) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			return nil, fmt.Errorf("encoding request body: %w", err)
		}
	}

	req, err := c.newRequest(method, path, nil, &buf)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	return c.do(req, maxTotalDuration)
}

func (c *Client) newRequest(method, path string, query url.Values, body io.Reader) (*http.Request, error) {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	return req, nil
}

func parseRetryAfter(v string, now time.Time) (time.Duration, bool) {
	if seconds, err := strconv.Atoi(v); err == nil {
		if seconds <= 0 {
			return 0, false
		}
		return time.Duration(seconds) * time.Second, true
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := t.Sub(now); d > 0 {
			return d, true
		}
	}
	return 0, false
}

func isIdempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodOptions:
		return true
	}
	return false
}

func (c *Client) do(req *http.Request, budget time.Duration) ([]byte, error) {
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	if c.verbose {
		fmt.Fprintf(os.Stderr, ">> %s %s\n", req.Method, req.URL.String())
	}

	ctx, cancel := context.WithTimeout(req.Context(), budget)
	defer cancel()
	req = req.WithContext(ctx)

	idempotent := isIdempotent(req.Method)
	var lastErr error
	backoff := initialBackoffValue

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			if deadline, ok := ctx.Deadline(); ok {
				if remaining := time.Until(deadline); remaining <= 0 || backoff >= remaining {
					if lastErr == nil {
						lastErr = ctx.Err()
					}
					return nil, fmt.Errorf("request budget exceeded after %d attempts: %w", attempt, lastErr)
				}
			}
			if c.verbose {
				fmt.Fprintf(os.Stderr, ">> retry %d/%d after %s\n", attempt, maxRetries, backoff)
			}
			timer := time.NewTimer(backoff)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				if lastErr == nil {
					lastErr = ctx.Err()
				}
				return nil, fmt.Errorf("request budget exceeded after %d attempts: %w", attempt, lastErr)
			}
			backoff *= 2

			if req.GetBody != nil {
				body, err := req.GetBody()
				if err != nil {
					return nil, fmt.Errorf("re-reading request body for retry: %w", err)
				}
				req.Body = body
			}
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			if !idempotent {
				return nil, fmt.Errorf("executing request: %w", err)
			}
			lastErr = fmt.Errorf("executing request: %w", err)
			continue
		}

		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			if !idempotent {
				return nil, fmt.Errorf("reading response body: %w", err)
			}
			lastErr = fmt.Errorf("reading response body: %w", err)
			continue
		}

		if c.verbose {
			fmt.Fprintf(os.Stderr, "<< %d %s\n", resp.StatusCode, http.StatusText(resp.StatusCode))
			if len(data) > 0 {
				fmt.Fprintf(os.Stderr, "<< %s\n", string(data))
			}
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			if retryAfter := resp.Header.Get("Retry-After"); retryAfter != "" {
				if d, ok := parseRetryAfter(retryAfter, time.Now()); ok {
					backoff = d
				}
			}
			lastErr = &APIError{
				StatusCode: resp.StatusCode,
				Body:       string(data),
				Message:    "rate limit exceeded",
			}
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, buildAPIError(resp.StatusCode, data)
		}

		return data, nil
	}

	return nil, fmt.Errorf("request failed after %d retries: %w", maxRetries, lastErr)
}

func buildAPIError(statusCode int, data []byte) *APIError {
	apiErr := &APIError{
		StatusCode: statusCode,
		Body:       string(data),
	}

	var errResp apiErrorResponse
	if json.Unmarshal(data, &errResp) != nil {
		return apiErr
	}
	if errResp.Message != "" {
		apiErr.Message = errResp.Message
	}
	if errResp.Code != "" {
		apiErr.Code = errResp.Code
	}
	switch v := errResp.Error.(type) {
	case string:
		if apiErr.Message == "" {
			apiErr.Message = v
		}
	case map[string]interface{}:
		if msg, ok := v["message"].(string); ok && apiErr.Message == "" {
			apiErr.Message = msg
		}
		if code, ok := v["code"].(string); ok && apiErr.Code == "" {
			apiErr.Code = code
		}
	}
	if apiErr.Message == "" && len(errResp.Errors) > 0 {
		apiErr.Message = errResp.Errors[0].Message
		if errResp.Errors[0].Field != "" {
			apiErr.Message = errResp.Errors[0].Field + ": " + apiErr.Message
		}
	}
	return apiErr
}
