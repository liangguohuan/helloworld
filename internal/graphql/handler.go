package graphql

import (
	"net/http"

	"helloworld/internal/data/ent"
	"helloworld/internal/graphql/generated"
	"helloworld/internal/graphql/resolver"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
)

// NewHandler creates a new GraphQL handler with the given ent client.
func NewHandler(client *ent.Client) http.Handler {
	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{
		Resolvers: resolver.NewResolver(client),
	}))
	return srv
}

// NewPlaygroundHandler creates a GraphQL Playground handler.
func NewPlaygroundHandler(title string, endpoint string) http.Handler {
	return playground.Handler(title, endpoint)
}
