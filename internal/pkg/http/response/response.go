package response

import (
	"net/http"

	"github.com/go-kratos/kratos/v2/errors"
)

// Response is the unified HTTP response envelope
type Response struct {
	Code    int         `json:"code"`           // HTTP status code
	Message string      `json:"message"`        // Human-readable message
	Data    interface{} `json:"data,omitempty"` // Response data
	Meta    interface{} `json:"meta,omitempty"` // Metadata (pagination, etc.)
}

// PaginationMeta represents pagination metadata
type PaginationMeta struct {
	Page       int   `json:"page"`        // Current page (1-indexed)
	PageSize   int   `json:"page_size"`   // Items per page
	TotalItems int64 `json:"total_items"` // Total items
	TotalPages int64 `json:"total_pages"` // Total pages
}

// Success creates a successful response
func Success(data interface{}) *Response {
	return &Response{
		Code:    http.StatusOK,
		Message: "success",
		Data:    data,
	}
}

// SuccessWithMeta creates a successful response with metadata
func SuccessWithMeta(data interface{}, meta interface{}) *Response {
	return &Response{
		Code:    http.StatusOK,
		Message: "success",
		Data:    data,
		Meta:    meta,
	}
}

// Error creates an error response
func Error(err error) *Response {
	code := http.StatusInternalServerError
	message := "internal server error"

	if e, ok := err.(*errors.Error); ok {
		code = int(e.Code)
		message = e.Message
	}

	return &Response{
		Code:    code,
		Message: message,
		Data:    nil,
	}
}

// Custom creates a custom response
func Custom(code int, message string, data interface{}) *Response {
	return &Response{
		Code:    code,
		Message: message,
		Data:    data,
	}
}

// Paginated creates a paginated response
func Paginated(data interface{}, page, pageSize int, total int64) *Response {
	totalPages := int64(0)
	if pageSize > 0 {
		totalPages = (total + int64(pageSize) - 1) / int64(pageSize)
	}

	meta := PaginationMeta{
		Page:       page,
		PageSize:   pageSize,
		TotalItems: total,
		TotalPages: totalPages,
	}

	return SuccessWithMeta(data, meta)
}
