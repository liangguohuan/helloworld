package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// CasbinRule holds the schema definition for the CasbinRule entity.
type CasbinRule struct {
	ent.Schema
}

// Fields of the CasbinRule.
func (CasbinRule) Fields() []ent.Field {
	return []ent.Field{
		field.String("ptype").
			MaxLen(100),
		field.String("v0").
			MaxLen(100).
			Optional(),
		field.String("v1").
			MaxLen(100).
			Optional(),
		field.String("v2").
			MaxLen(100).
			Optional(),
		field.String("v3").
			MaxLen(100).
			Optional(),
		field.String("v4").
			MaxLen(100).
			Optional(),
		field.String("v5").
			MaxLen(100).
			Optional(),
	}
}

// Indexes of the CasbinRule.
func (CasbinRule) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("ptype", "v0", "v1", "v2", "v3", "v4", "v5"),
	}
}

// Annotations of CasbinRule.
func (CasbinRule) Annotations() []schema.Annotation {
	return []schema.Annotation{
		// Skip CasbinRule from GraphQL (internal use only)
		entgql.Skip(entgql.SkipAll),
	}
}
