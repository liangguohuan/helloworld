package handler

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"helloworld/internal/biz"
	"helloworld/internal/data/ent"
	gqlerrors "helloworld/internal/graphql/errors"
	"helloworld/internal/graphql/generated"
	"helloworld/internal/graphql/resolver"
	"helloworld/internal/pkg/jwt"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	gqlast "github.com/vektah/gqlparser/v2/ast"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type contextKey string

const UserIDContextKey contextKey = "user_id"

// NewHandler creates a new GraphQL handler with the given ent client.
func NewHandler(client *ent.Client, casbinUc *biz.CasbinUsecase) http.Handler {
	config := generated.Config{
		Resolvers: resolver.NewResolver(client, casbinUc),
	}

	config.Directives.Auth = func(ctx context.Context, obj any, next graphql.Resolver, policy string, act string) (any, error) {
		userID, ok := ctx.Value(UserIDContextKey).(string)
		if !ok {
			return nil, gqlerrors.Unauthorized("missing user context")
		}

		allowed, err := casbinUc.Enforce(ctx, userID, policy, act)
		if err != nil {
			return nil, gqlerrors.Internal(fmt.Sprintf("authorization error: %v", err))
		}
		if !allowed {
			return nil, gqlerrors.Forbidden(fmt.Sprintf("user %s not allowed to %s %s", userID, act, policy))
		}

		return next(ctx)
	}

	srv := handler.NewDefaultServer(generated.NewExecutableSchema(config))
	srv.SetErrorPresenter(gqlerrors.ErrorPresenter)

	// Add OpenTelemetry tracing interceptor
	srv.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
		tracer := otel.Tracer("graphql")

		// Get operation context
		oc := graphql.GetOperationContext(ctx)

		// Extract operation name with fallback logic
		operationName := oc.OperationName
		if operationName == "" && oc.Operation != nil {
			// Try to get name from operation definition
			if oc.Operation.Name != "" {
				operationName = oc.Operation.Name
			} else if len(oc.Operation.SelectionSet) > 0 {
				// For anonymous operations, use first field as identifier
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
			// Fallback to operation type if no name available
			spanName = fmt.Sprintf("graphql.%s", string(oc.Operation.Operation))
		}

		ctx, span := tracer.Start(ctx, spanName, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()

		// Add standard component tag for easy filtering
		span.SetAttributes(
			attribute.String("component", "graphql"),
			attribute.String("db.system", "graphql"),
		)

		// Add HTTP-level attributes for better searchability
		if req := graphql.GetRequestContext(ctx); req != nil && req.RawQuery != "" {
			span.SetAttributes(
				attribute.String("http.method", "POST"), // GraphQL is always POST
				attribute.String("http.url", "/query"),
				attribute.String("http.target", "/query"),
			)
		}

		// Add user context if available (extracted from JWT in NewAuthHandler)
		if userID, ok := ctx.Value(UserIDContextKey).(string); ok && userID != "" {
			span.SetAttributes(
				attribute.String("user.id", userID),
				attribute.String("enduser.id", userID), // Semantic convention
			)
		}

		// Add GraphQL operation details as span attributes
		attrs := []attribute.KeyValue{
			attribute.String("graphql.operation.name", operationName),
		}

		if oc.Operation != nil {
			attrs = append(attrs, attribute.String("graphql.operation.type", string(oc.Operation.Operation)))
		}

		if oc.RawQuery != "" {
			attrs = append(attrs, attribute.String("graphql.query", oc.RawQuery))
		}

		// Add document information
		if oc.Doc != nil && len(oc.Doc.Operations) > 0 {
			attrs = append(attrs, attribute.Int("graphql.document.operations", len(oc.Doc.Operations)))
		}

		span.SetAttributes(attrs...)

		// Add variables if present (with sensitive data filtering)
		if len(oc.Variables) > 0 {
			span.SetAttributes(attribute.Int("graphql.variables.count", len(oc.Variables)))

			// Process each variable to filter sensitive data
			for key, value := range oc.Variables {
				// Convert value to string for processing
				valueStr := fmt.Sprintf("%v", value)

				// Check if the variable name indicates sensitive data
				isSensitive := isSensitiveVariable(key)

				if isSensitive {
					span.SetAttributes(attribute.String(fmt.Sprintf("graphql.variables.%s", key), "***REDACTED***"))
				} else {
					span.SetAttributes(attribute.String(fmt.Sprintf("graphql.variables.%s", key), valueStr))
				}
			}
		}

		// Execute the operation
		responseHandler := next(ctx)

		return func(ctx context.Context) *graphql.Response {
			resp := responseHandler(ctx)

			// Add response details
			if resp != nil {
				if len(resp.Errors) > 0 {
					span.SetStatus(codes.Error, "GraphQL errors occurred")
					span.SetAttributes(
						attribute.Int("graphql.errors.count", len(resp.Errors)),
						attribute.Int("http.status_code", 200), // GraphQL returns 200 even with errors
					)
					for i, err := range resp.Errors {
						span.SetAttributes(
							attribute.String(fmt.Sprintf("graphql.error.%d.message", i), err.Message),
							attribute.String(fmt.Sprintf("graphql.error.%d.path", i), fmt.Sprintf("%v", err.Path)),
						)
					}
				} else {
					span.SetStatus(codes.Ok, "Success")
					span.SetAttributes(attribute.Int("http.status_code", 200))
				}

				// Add data presence indicator
				if resp.Data != nil {
					span.SetAttributes(attribute.Bool("graphql.has_data", true))
				}
			}

			return resp
		}
	})

	return srv
}

// NewAuthHandler creates a new GraphQL handler with JWT authentication and Casbin RBAC.
func NewAuthHandler(client *ent.Client, jwtKey string, casbinUc *biz.CasbinUsecase) http.Handler {
	gqlHandler := NewHandler(client, casbinUc)

	// Create JWT validator with default configuration
	validator := jwt.NewValidator(jwt.DefaultConfig(jwtKey))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract and validate JWT token
		authHeader := r.Header.Get("Authorization")
		claims, err := validator.ParseBearerToken(authHeader)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"errors":[{"message":"authentication error: %s"}]}`, err.Error()), http.StatusUnauthorized)
			return
		}

		// Enforce Casbin Policy (optional - currently commented out)
		// Resource: /query, Action: POST
		// allowed, err := casbinUc.Enforce(r.Context(), claims.UserID, "/query", "POST")
		// if err != nil {
		// 	http.Error(w, fmt.Sprintf(`{"errors":[{"message":"authorization error: %v"}]}`, err), http.StatusInternalServerError)
		// 	return
		// }
		// if !allowed {
		// 	http.Error(w, `{"errors":[{"message":"permission denied"}]}`, http.StatusForbidden)
		// 	return
		// }

		// Inject user ID into context for resolvers
		ctx := context.WithValue(r.Context(), UserIDContextKey, claims.UserID)

		// Token is valid and authorized, proceed with GraphQL request
		gqlHandler.ServeHTTP(w, r.WithContext(ctx))
	})
}

// NewPlaygroundHandler creates a GraphQL Playground handler.
func NewPlaygroundHandler(title string, endpoint string) http.Handler {
	return playground.Handler(title, endpoint)
}

// isSensitiveVariable checks if a variable name indicates sensitive data
func isSensitiveVariable(name string) bool {
	sensitiveKeywords := []string{
		"password", "passwd", "pwd",
		"token", "access_token", "refresh_token", "jwt", "bearer",
		"secret", "api_key", "apikey",
		"credit_card", "card_number", "cvv", "ccv",
		"ssn", "social_security",
		"private_key", "privatekey",
		"authorization",
		"key", "cert", "certificate",
		"pin", "cvv", "cvc",
		"otp", "code",
	}

	nameLower := strings.ToLower(name)
	for _, keyword := range sensitiveKeywords {
		if strings.Contains(nameLower, keyword) {
			return true
		}
	}
	return false
}
