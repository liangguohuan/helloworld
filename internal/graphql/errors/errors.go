package errors

import (
	"context"

	"github.com/vektah/gqlparser/v2/gqlerror"
)

// Error codes for GraphQL errors
const (
	CodeUnauthorized = "UNAUTHORIZED"
	CodeForbidden    = "FORBIDDEN"
	CodeNotFound     = "NOT_FOUND"
	CodeValidation   = "VALIDATION_ERROR"
	CodeInternal     = "INTERNAL_ERROR"
	CodeBadRequest   = "BAD_REQUEST"
	CodeConflict     = "CONFLICT"
)

// GraphQLError represents a standardized GraphQL error with extensions
type GraphQLError struct {
	Message    string                 `json:"message"`
	Code       string                 `json:"code,omitempty"`
	Extensions map[string]interface{} `json:"extensions,omitempty"`
}

// Error implements the error interface
func (e *GraphQLError) Error() string {
	return e.Message
}

// New creates a new GraphQL error with code
func New(message, code string) *GraphQLError {
	return &GraphQLError{
		Message: message,
		Code:    code,
	}
}

// NewWithExtensions creates a new GraphQL error with code and extensions
func NewWithExtensions(message, code string, extensions map[string]interface{}) *GraphQLError {
	return &GraphQLError{
		Message:    message,
		Code:       code,
		Extensions: extensions,
	}
}

// Unauthorized creates an unauthorized error
func Unauthorized(message string) *GraphQLError {
	if message == "" {
		message = "Authentication required"
	}
	return New(message, CodeUnauthorized)
}

// Forbidden creates a forbidden error
func Forbidden(message string) *GraphQLError {
	if message == "" {
		message = "Access denied"
	}
	return New(message, CodeForbidden)
}

// NotFound creates a not found error
func NotFound(message string) *GraphQLError {
	if message == "" {
		message = "Resource not found"
	}
	return New(message, CodeNotFound)
}

// Validation creates a validation error
func Validation(message string) *GraphQLError {
	if message == "" {
		message = "Validation failed"
	}
	return New(message, CodeValidation)
}

// Internal creates an internal server error
func Internal(message string) *GraphQLError {
	if message == "" {
		message = "Internal server error"
	}
	return New(message, CodeInternal)
}

// BadRequest creates a bad request error
func BadRequest(message string) *GraphQLError {
	if message == "" {
		message = "Bad request"
	}
	return New(message, CodeBadRequest)
}

// Conflict creates a conflict error
func Conflict(message string) *GraphQLError {
	if message == "" {
		message = "Resource conflict"
	}
	return New(message, CodeConflict)
}

// ErrorPresenter converts errors to GraphQL errors
func ErrorPresenter(ctx context.Context, err error) *gqlerror.Error {
	// If it's already a GraphQLError, convert it
	if gqlErr, ok := err.(*GraphQLError); ok {
		extensions := make(map[string]interface{})
		if gqlErr.Code != "" {
			extensions["code"] = gqlErr.Code
		}
		// Merge any additional extensions
		for k, v := range gqlErr.Extensions {
			extensions[k] = v
		}

		return &gqlerror.Error{
			Message:    gqlErr.Message,
			Extensions: extensions,
		}
	}

	// For regular errors, wrap them as internal errors
	return &gqlerror.Error{
		Message: err.Error(),
		Extensions: map[string]interface{}{
			"code": CodeInternal,
		},
	}
}
