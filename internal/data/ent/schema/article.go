package schema

import (
	"time"

	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/vektah/gqlparser/v2/ast"
)

// Article holds the schema definition for the Article entity.
type Article struct {
	ent.Schema
}

// Fields of the Article.
func (Article) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("title").NotEmpty().MaxLen(200),
		field.Text("content").NotEmpty(),
		field.String("summary").Optional().MaxLen(500),
		field.String("cover_image").Optional().MaxLen(500),
		field.Int64("author_id"),
		field.String("category").Optional().MaxLen(100),
		field.Strings("tags").Optional(),
		field.Enum("status").
			Values("draft", "published", "deleted").
			Default("draft"),
		field.Time("published_at").Optional().Nillable(),
		field.Time("created_at").Default(time.Now),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

// Edges of the Article.
func (Article) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("author", User.Type).
			Ref("articles").
			Field("author_id").
			Unique().
			Required(),
	}
}

// Annotations of the Article.
func (Article) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.QueryField().Directives(entgql.NewDirective("auth",
			&ast.Argument{Name: "policy", Value: &ast.Value{Raw: "/articles", Kind: ast.StringValue}},
			&ast.Argument{Name: "act", Value: &ast.Value{Raw: "read", Kind: ast.StringValue}},
		)),
		entgql.Mutations(entgql.MutationCreate(), entgql.MutationUpdate()),
		entgql.RelayConnection(),
	}
}
