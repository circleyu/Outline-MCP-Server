package outline

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// APIError represents an Outline API error
type APIError struct {
	StatusCode int
	Message    string
	ErrorCode  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Outline API error (%d): %s", e.StatusCode, e.Message)
}

// parseError parses an error response
func (c *Client) parseError(resp *http.Response) error {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read error response: %w", err)
	}

	var errorResp struct {
		Error     string `json:"error"`
		Status    int    `json:"status"`
		ErrorCode string `json:"errorCode"`
	}

	if err := json.Unmarshal(body, &errorResp); err != nil {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    string(body),
		}
	}

	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    errorResp.Error,
		ErrorCode:  errorResp.ErrorCode,
	}
}

// IsAuthError checks if the error is an authentication error (supports wrapped errors)
func IsAuthError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 401
	}
	return false
}

// IsNotFoundError checks if the error is a not found error (supports wrapped errors)
func IsNotFoundError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 404
	}
	return false
}

// IsValidationError checks if the error is a validation error (supports wrapped errors)
func IsValidationError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == 400
	}
	return false
}
