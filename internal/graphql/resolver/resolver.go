package resolver

import (
	"helloworld/internal/biz"
	"helloworld/internal/data/ent"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct {
	client *ent.Client
	uc     *biz.CasbinUsecase
}

// NewResolver creates a new GraphQL resolver with the given ent client.
func NewResolver(client *ent.Client, uc *biz.CasbinUsecase) *Resolver {
	return &Resolver{client: client, uc: uc}
}
