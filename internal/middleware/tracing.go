package middleware

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/go-kratos/kratos/v2/middleware"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// TracingPayloadMiddleware captures request and response payloads in traces
func TracingPayloadMiddleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req interface{}) (interface{}, error) {
			// Get the current span from context
			span := trace.SpanFromContext(ctx)

			// Capture request payload with sensitive data filtered
			if reqData, err := json.Marshal(req); err == nil {
				filtered := filterSensitiveData(reqData)
				span.SetAttributes(attribute.String("request.payload", string(filtered)))
			}

			// Call the handler
			reply, err := handler(ctx, req)

			// Capture response payload with sensitive data filtered
			if reply != nil {
				if respData, jsonErr := json.Marshal(reply); jsonErr == nil {
					filtered := filterSensitiveData(respData)
					span.SetAttributes(attribute.String("response.payload", string(filtered)))
				}
			}

			// Capture error if present
			if err != nil {
				span.SetAttributes(attribute.String("error.message", err.Error()))
			}

			return reply, err
		}
	}
}

// filterSensitiveData masks sensitive fields in JSON data
func filterSensitiveData(data []byte) []byte {
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		return data // Return original if not valid JSON
	}

	// List of sensitive field names (case-insensitive)
	sensitiveFields := []string{
		"password", "passwd", "pwd",
		"token", "access_token", "refresh_token", "jwt", "bearer",
		"secret", "api_key", "apikey",
		"credit_card", "card_number", "cvv", "ccv",
		"ssn", "social_security",
		"private_key", "privatekey",
		"authorization",
	}

	maskSensitiveFields(obj, sensitiveFields)

	filtered, err := json.Marshal(obj)
	if err != nil {
		return data
	}
	return filtered
}

// maskSensitiveFields recursively masks sensitive fields in map
func maskSensitiveFields(obj map[string]interface{}, sensitiveFields []string) {
	for key, value := range obj {
		// Check if key is sensitive (case-insensitive)
		lowerKey := strings.ToLower(key)
		for _, sensitive := range sensitiveFields {
			if strings.Contains(lowerKey, sensitive) {
				obj[key] = "***REDACTED***"
				goto nextField
			}
		}

		// Recursively process nested objects
		switch v := value.(type) {
		case map[string]interface{}:
			maskSensitiveFields(v, sensitiveFields)
		case []interface{}:
			for _, item := range v {
				if m, ok := item.(map[string]interface{}); ok {
					maskSensitiveFields(m, sensitiveFields)
				}
			}
		}
	nextField:
	}
}
