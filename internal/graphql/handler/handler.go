package handler

import (
	"context"
	"fmt"
	"net/http"

	"helloworld/internal/biz"
	"helloworld/internal/data/ent"
	gqlerrors "helloworld/internal/graphql/errors"
	"helloworld/internal/graphql/generated"
	"helloworld/internal/graphql/resolver"
	"helloworld/internal/pkg/jwt"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
)

type contextKey string

const UserIDContextKey contextKey = "user_id"

// NewHandler creates a new GraphQL handler with the given ent client.
func NewHandler(client *ent.Client, casbinUc *biz.CasbinUsecase) http.Handler {
	config := generated.Config{
		Resolvers: resolver.NewResolver(client, casbinUc),
	}

	config.Directives.Auth = func(ctx context.Context, obj interface{}, next graphql.Resolver, policy string, act string) (interface{}, error) {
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
