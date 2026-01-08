package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/99designs/gqlgen/graphql"
	gqlast "github.com/vektah/gqlparser/v2/ast"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Tracer implements graphql.HandlerExtension and graphql.OperationInterceptor
// to add OpenTelemetry tracing with sensitive data filtering.
type Tracer struct{}

// ExtensionName returns the name of the extension.
func (t Tracer) ExtensionName() string {
	return "OpenTelemetryTracer"
}

// Validate validates the extension configuration.
func (t Tracer) Validate(schema graphql.ExecutableSchema) error {
	return nil
}

// InterceptOperation intercepts the GraphQL operation to add tracing.
func (t Tracer) InterceptOperation(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
	tracer := otel.Tracer("graphql")

	// Get operation context
	oc := graphql.GetOperationContext(ctx)

	// Extract operation name with fallback logic
	operationName := oc.OperationName
	if operationName == "" && oc.Operation != nil {
		if oc.Operation.Name != "" {
			operationName = oc.Operation.Name
		} else if len(oc.Operation.SelectionSet) > 0 {
			if field, ok := oc.Operation.SelectionSet[0].(*gqlast.Field); ok {
				operationName = field.Name
			}
		}
	}

	// Create span with operation name
	spanName := "graphql.operation"
	if operationName != "" {
		spanName = fmt.Sprintf("graphql.%s", operationName)
	} else if oc.Operation != nil {
		spanName = fmt.Sprintf("graphql.%s", string(oc.Operation.Operation))
	}

	ctx, span := tracer.Start(ctx, spanName, trace.WithSpanKind(trace.SpanKindServer))
	// We defer span.End() in the returned ResponseHandler wrapper to include response processing time

	// Common attributes
	attrs := []attribute.KeyValue{
		attribute.String("component", "graphql"),
		attribute.String("db.system", "graphql"),
	}

	// HTTP attributes
	if req := graphql.GetRequestContext(ctx); req != nil && req.RawQuery != "" {
		attrs = append(attrs,
			attribute.String("http.method", "POST"),
			attribute.String("http.url", "/query"),
			attribute.String("http.target", "/query"),
		)
	}

	// User context
	if userID, ok := ctx.Value(UserIDContextKey).(string); ok && userID != "" {
		attrs = append(attrs,
			attribute.String("user.id", userID),
			attribute.String("enduser.id", userID),
		)
	}

	// Operation details
	attrs = append(attrs, attribute.String("graphql.operation.name", operationName))
	if oc.Operation != nil {
		attrs = append(attrs, attribute.String("graphql.operation.type", string(oc.Operation.Operation)))
	}
	if oc.RawQuery != "" {
		attrs = append(attrs, attribute.String("graphql.query", oc.RawQuery))
	}
	if oc.Doc != nil && len(oc.Doc.Operations) > 0 {
		attrs = append(attrs, attribute.Int("graphql.document.operations", len(oc.Doc.Operations)))
	}

	span.SetAttributes(attrs...)

	// Handle Variables with deep masking (similar to middleware's request.payload)
	if len(oc.Variables) > 0 {
		span.SetAttributes(attribute.Int("graphql.variables.count", len(oc.Variables)))

		// Create a deep copy to avoid modifying original variables during masking
		varsCopy := make(map[string]interface{})
		for k, v := range oc.Variables {
			varsCopy[k] = v
		}

		// Apply masking
		maskSensitiveFields(varsCopy, sensitiveFields)

		// Add full variables as request payload (consistent with middleware pattern)
		if jsonBytes, err := json.Marshal(varsCopy); err == nil {
			span.SetAttributes(attribute.String("request.payload", string(jsonBytes)))
		}

		// Add each variable as an individual attribute for detailed analysis
		for key, value := range varsCopy {
			span.SetAttributes(attribute.String(fmt.Sprintf("graphql.variables.%s", key), fmt.Sprintf("%v", value)))
		}
	}

	// Execute the operation
	responseHandler := next(ctx)

	return func(ctx context.Context) *graphql.Response {
		defer span.End()
		resp := responseHandler(ctx)

		if resp != nil {
			// Capture response data with sensitive data filtering
			if resp.Data != nil && len(resp.Data) > 0 {
				span.SetAttributes(attribute.Bool("graphql.has_data", true))
				filteredData := filterSensitiveData(resp.Data)
				span.SetAttributes(attribute.String("response.payload", string(filteredData)))
			} else {
				span.SetAttributes(attribute.Bool("graphql.has_data", false))
			}

			// Handle errors with detailed information
			if len(resp.Errors) > 0 {
				span.SetStatus(codes.Error, "GraphQL errors occurred")
				span.SetAttributes(
					attribute.Int("graphql.errors.count", len(resp.Errors)),
					attribute.Int("http.status_code", 200),
					attribute.Bool("error", true),
				)

				// Capture detailed error information
				var errorMessages []string
				for i, err := range resp.Errors {
					errorMessages = append(errorMessages, err.Message)

					// Set individual error attributes
					span.SetAttributes(
						attribute.String(fmt.Sprintf("graphql.error.%d.message", i), err.Message),
						attribute.String(fmt.Sprintf("graphql.error.%d.path", i), fmt.Sprintf("%v", err.Path)),
					)

					// Capture error extensions if available
					if len(err.Extensions) > 0 {
						if extJSON, jsonErr := json.Marshal(err.Extensions); jsonErr == nil {
							span.SetAttributes(
								attribute.String(fmt.Sprintf("graphql.error.%d.extensions", i), string(extJSON)),
							)
						}

						// Capture specific extension fields for better visibility
						if code, ok := err.Extensions["code"].(string); ok {
							span.SetAttributes(attribute.String(fmt.Sprintf("graphql.error.%d.code", i), code))
						}
					}

					// Capture location information
					if len(err.Locations) > 0 {
						span.SetAttributes(
							attribute.String(fmt.Sprintf("graphql.error.%d.locations", i),
								fmt.Sprintf("%v", err.Locations)),
						)
					}
				}

				// Set a combined error message for easier searching
				span.SetAttributes(attribute.String("error.message", strings.Join(errorMessages, "; ")))

				// Record error event with full details
				span.RecordError(fmt.Errorf("GraphQL errors: %s", strings.Join(errorMessages, "; ")))
			} else {
				span.SetStatus(codes.Ok, "Success")
				span.SetAttributes(
					attribute.Int("http.status_code", 200),
					attribute.Bool("error", false),
				)
			}

			// Capture response extensions if available
			if len(resp.Extensions) > 0 {
				if extJSON, jsonErr := json.Marshal(resp.Extensions); jsonErr == nil {
					span.SetAttributes(attribute.String("graphql.response.extensions", string(extJSON)))
				}
			}
		} else {
			// Response is nil - this is an exceptional case
			span.SetStatus(codes.Error, "No response returned")
			span.SetAttributes(
				attribute.Bool("error", true),
				attribute.String("error.message", "GraphQL operation returned nil response"),
			)
			span.RecordError(fmt.Errorf("nil response from GraphQL operation"))
		}

		return resp
	}
}

// Internal utilities adapted from internal/middleware/tracing.go

var sensitiveFields = []string{
	"password", "passwd", "pwd",
	"token", "access_token", "refresh_token", "jwt", "bearer",
	"secret", "api_key", "apikey",
	"credit_card", "card_number", "cvv", "ccv",
	"ssn", "social_security",
	"private_key", "privatekey",
	"authorization",
	"key", "cert", "certificate",
	"pin", "otp", "code",
}

// filterSensitiveData masks sensitive fields in JSON data
func filterSensitiveData(data []byte) []byte {
	var obj map[string]interface{}
	if err := json.Unmarshal(data, &obj); err != nil {
		// If it's not an object (e.g. array), try array
		var arr []interface{}
		if err2 := json.Unmarshal(data, &arr); err2 == nil {
			maskSensitiveFieldsInArray(arr, sensitiveFields)
			filtered, _ := json.Marshal(arr)
			return filtered
		}
		return data // Return original if not valid JSON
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
			maskSensitiveFieldsInArray(v, sensitiveFields)
		// Handle generated.Map which might be used in some cases, though usually standard types
		case map[string]string:
			// Simple map
		}
	nextField:
	}
}

func maskSensitiveFieldsInArray(arr []interface{}, sensitiveFields []string) {
	for _, item := range arr {
		if m, ok := item.(map[string]interface{}); ok {
			maskSensitiveFields(m, sensitiveFields)
		}
	}
}
