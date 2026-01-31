package outline

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// doRequestWithRetry performs an HTTP request with retry logic.
// maxRetries is the number of retries; total attempts = maxRetries + 1.
func (c *Client) doRequestWithRetry(ctx context.Context, method, endpoint string, body interface{}, maxRetries int) (*http.Response, error) {
	var lastErr error

	for i := 0; i <= maxRetries; i++ {
		resp, err := c.doRequest(ctx, method, endpoint, body)
		if err == nil {
			// Check if it's a retryable error
			if resp.StatusCode < 500 {
				return resp, nil
			}
			// 5xx error, can retry
			resp.Body.Close()
		} else {
			lastErr = err
		}

		// Exponential backoff before next attempt (skip after last attempt)
		if i < maxRetries {
			backoff := time.Duration(i+1) * time.Second
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}
	}

	return nil, fmt.Errorf("request failed after %d retries: %w", maxRetries, lastErr)
}
