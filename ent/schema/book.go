package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Book struct {
	ent.Schema
}

func (Book) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").
			NotEmpty(),

		field.String("isbn").
			NotEmpty().
			Unique(),

		field.Int("published_year").
			Positive(),
	}
}
func (Book) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("author", Author.Type).
			Ref("books").
			Unique().
			Required(),
		edge.To("loans", Loan.Type),
	}
}
