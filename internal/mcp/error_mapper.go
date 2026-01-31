package mcp

import (
	"errors"
	"fmt"

	"github.com/circleyu/outline-mcp/internal/outline"
)

// mapOutlineErrorToMCPError maps Outline API errors to MCP errors (supports wrapped errors)
func mapOutlineErrorToMCPError(err error) *RPCError {
	var apiErr *outline.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case 401:
			return &RPCError{
				Code:    -32001,
				Message: "認證失敗，請檢查 API Key 是否正確",
			}
		case 403:
			return &RPCError{
				Code:    -32002,
				Message: "權限不足，無法存取請求的資源",
			}
		case 404:
			return &RPCError{
				Code:    -32003,
				Message: "請求的資源不存在",
			}
		case 400:
			return &RPCError{
				Code:    InvalidParams,
				Message: fmt.Sprintf("請求參數錯誤: %s", apiErr.Message),
			}
		case 429:
			return &RPCError{
				Code:    -32004,
				Message: "請求過於頻繁，請稍後再試",
			}
		default:
			return &RPCError{
				Code:    InternalError,
				Message: fmt.Sprintf("Outline API 錯誤 (%d): %s", apiErr.StatusCode, apiErr.Message),
			}
		}
	}

	// Default error
	return &RPCError{
		Code:    InternalError,
		Message: fmt.Sprintf("內部錯誤: %v", err),
	}
}
