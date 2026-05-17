// pkg/httpclient/client.go
package httpclient

import (
	"context"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"time"
)

// ============ ERRORS ============

type RetryableError struct {
	Code int
	Msg  string
}

func (e *RetryableError) Error() string {
	if e.Code > 0 {
		return fmt.Sprintf("HTTP %d: %s", e.Code, e.Msg)
	}
	return e.Msg
}

type NonRetryableError struct {
	Code int
	Msg  string
}

func (e *NonRetryableError) Error() string {
	return fmt.Sprintf("HTTP %d (non-retryable): %s", e.Code, e.Msg)
}

func isNonRetryable(err error) bool {
	_, ok := err.(*NonRetryableError)
	return ok
}

// ============ CLIENT ============

type Client struct {
	http       *http.Client
	maxRetries int
	baseDelay  time.Duration
	timeout    time.Duration
}

func NewClient(timeout time.Duration) *Client {
	return &Client{
		http:       &http.Client{Timeout: timeout},
		maxRetries: 3,
		baseDelay:  500 * time.Millisecond,
		timeout:    timeout,
	}
}

func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	return c.doWithRetry(ctx, "GET", url, nil)
}

func (c *Client) Post(ctx context.Context, url string, body io.Reader) ([]byte, error) {
	return c.doWithRetry(ctx, "POST", url, body)
}

func (c *Client) doWithRetry(ctx context.Context, method, url string, body io.Reader) ([]byte, error) {
	var lastErr error

	for attempt := 0; attempt < c.maxRetries; attempt++ {
		if attempt > 0 {
			delay := c.backoff(attempt)
			fmt.Printf("[Retry %d] %s %s — waiting %v\n", attempt+1, method, url, delay)

			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		respBody, err := c.doOnce(ctx, method, url, body)
		if err == nil {
			return respBody, nil
		}

		if isNonRetryable(err) {
			return nil, err
		}

		lastErr = err
		fmt.Printf("[Error] %s %s — %v\n", method, url, err)
	}

	return nil, fmt.Errorf("max retries exhausted: %w", lastErr)
}

func (c *Client) doOnce(ctx context.Context, method, url string, body io.Reader) ([]byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, method, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 Chrome/91.0")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			return nil, &RetryableError{Msg: "timeout"}
		}
		return nil, &RetryableError{Msg: err.Error()}
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return respBody, nil
	case resp.StatusCode == 400, resp.StatusCode == 401,
		resp.StatusCode == 403, resp.StatusCode == 404:
		return nil, &NonRetryableError{Code: resp.StatusCode, Msg: string(respBody)}
	default:
		return nil, &RetryableError{Code: resp.StatusCode, Msg: string(respBody)}
	}
}

func (c *Client) backoff(attempt int) time.Duration {
	base := float64(c.baseDelay) * math.Pow(2, float64(attempt-1))
	jitter := time.Duration(rand.Int63n(250)) * time.Millisecond
	return time.Duration(base) + jitter
}
