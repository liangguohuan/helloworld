package graphql

import (
	"net/http"
	"strings"

	"helloworld/internal/data/ent"
	"helloworld/internal/graphql/generated"
	"helloworld/internal/graphql/resolver"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

// NewHandler creates a new GraphQL handler with the given ent client.
func NewHandler(client *ent.Client) http.Handler {
	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver.NewResolver(client),
	}))
	return srv
}

// NewAuthHandler creates a new GraphQL handler with JWT authentication.
func NewAuthHandler(client *ent.Client, jwtKey string) http.Handler {
	gqlHandler := NewHandler(client)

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

		// Token is valid, proceed with GraphQL request
		gqlHandler.ServeHTTP(w, r)
	})
}

// NewPlaygroundHandler creates a GraphQL Playground handler.
func NewPlaygroundHandler(title string, endpoint string) http.Handler {
	return playground.Handler(title, endpoint)
}
