package graphql

import (
    "context"
    "fmt"
    "net/http"
    "strings"

    "helloworld/internal/biz"
    "helloworld/internal/data/ent"
    "helloworld/internal/graphql/generated"
    "helloworld/internal/graphql/resolver"

    "github.com/99designs/gqlgen/graphql"
    "github.com/99designs/gqlgen/graphql/handler"
    "github.com/99designs/gqlgen/graphql/playground"
    jwtv5 "github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserIDContextKey contextKey = "user_id"

// NewHandler creates a new GraphQL handler with the given ent client.
func NewHandler(client *ent.Client, casbinUc *biz.CasbinUsecase) http.Handler {
    config := generated.Config{
        Resolvers: resolver.NewResolver(client),
    }

    config.Directives.Auth = func(ctx context.Context, obj interface{}, next graphql.Resolver, policy string, act string) (interface{}, error) {
        userID, ok := ctx.Value(UserIDContextKey).(string)
        if !ok {
            return nil, fmt.Errorf("access denied: missing user context")
        }

        allowed, err := casbinUc.Enforce(ctx, userID, policy, act)
        if err != nil {
            return nil, fmt.Errorf("authorization error: %w", err)
        }
        if !allowed {
            return nil, fmt.Errorf("access denied: user %s not allowed to %s %s", userID, act, policy)
        }

        return next(ctx)
    }

    srv := handler.NewDefaultServer(generated.NewExecutableSchema(config))
    return srv
}

// NewAuthHandler creates a new GraphQL handler with JWT authentication and Casbin RBAC.
func NewAuthHandler(client *ent.Client, jwtKey string, casbinUc *biz.CasbinUsecase) http.Handler {
    gqlHandler := NewHandler(client, casbinUc)

    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Extract token from Authorization header
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, `{"errors":[{"message":"missing authorization header"}]}`, http.StatusUnauthorized)
            return
        }

        // Parse "Bearer <token>"
        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || parts[0] != "Bearer" {
            http.Error(w, `{"errors":[{"message":"invalid authorization header format"}]}`, http.StatusUnauthorized)
            return
        }
        tokenString := parts[1]

        // Validate JWT token
        token, err := jwtv5.Parse(tokenString, func(token *jwtv5.Token) (interface{}, error) {
            return []byte(jwtKey), nil
        })
        if err != nil || !token.Valid {
            http.Error(w, `{"errors":[{"message":"invalid or expired token"}]}`, http.StatusUnauthorized)
            return
        }

        // Extract user_id from claims
        claims, ok := token.Claims.(jwtv5.MapClaims)
        if !ok {
            http.Error(w, `{"errors":[{"message":"invalid token claims"}]}`, http.StatusUnauthorized)
            return
        }

        userID, ok := claims["user_id"]
        if !ok {
            http.Error(w, `{"errors":[{"message":"missing user_id in token"}]}`, http.StatusUnauthorized)
            return
        }

        // Convert user_id to string
        var userIDStr string
        switch v := userID.(type) {
        case string:
            userIDStr = v
        case float64:
            userIDStr = fmt.Sprintf("%.0f", v)
        default:
            http.Error(w, `{"errors":[{"message":"invalid user_id type"}]}`, http.StatusUnauthorized)
            return
        }

        // Enforce Casbin Policy
        // Resource: /query, Action: POST
        //allowed, err := casbinUc.Enforce(r.Context(), userIDStr, "/query", "POST")
        //if err != nil {
        //	http.Error(w, fmt.Sprintf(`{"errors":[{"message":"authorization error: %v"}]}`, err), http.StatusInternalServerError)
        //	return
        //}
        //if !allowed {
        //	http.Error(w, `{"errors":[{"message":"permission denied"}]}`, http.StatusForbidden)
        //	return
        //}

        // Iterate over request context to inject user ID if needed by resolvers
        ctx := context.WithValue(r.Context(), UserIDContextKey, userIDStr)

        // Token is valid and authorized, proceed with GraphQL request
        gqlHandler.ServeHTTP(w, r.WithContext(ctx))
    })
}

// NewPlaygroundHandler creates a GraphQL Playground handler.
func NewPlaygroundHandler(title string, endpoint string) http.Handler {
    return playground.Handler(title, endpoint)
}
