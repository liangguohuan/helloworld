//go:build ignore

package main

import (
	"log"

	"entgo.io/contrib/entgql"
	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

func main() {
	ex, err := entgql.NewExtension(
		// Generate GQL schema from ent schema.
		entgql.WithSchemaGenerator(),
		// Generate the basic Node interface.
		entgql.WithWhereInputs(true),
		// Use Relay mutation input
		entgql.WithRelaySpec(true),
		entgql.WithConfigPath("../../graphql/gqlgen.yml"),
		entgql.WithSchemaPath("../../graphql/schema/ent.graphqls"),
	)
	if err != nil {
		log.Fatalf("creating entgql extension: %v", err)
	}
	opts := []entc.Option{
		entc.Extensions(ex),
	}
	if err := entc.Generate("./schema", &gen.Config{}, opts...); err != nil {
		log.Fatalf("running ent codegen: %v", err)
	}
}
