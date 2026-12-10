package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Member struct {
	ent.Schema
}

func (Member) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty(),

		field.String("email").
			NotEmpty().
			Unique(),

		field.Time("joined_at").
			Default(time.Now),
	}
}
func (Member) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("loans", Loan.Type),
	}
}
