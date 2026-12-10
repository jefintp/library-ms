package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Loan struct {
	ent.Schema
}

func (Loan) Fields() []ent.Field {
	return []ent.Field{
		field.Time("borrowed_at").
			Default(time.Now),

		field.Time("due_at"),

		field.Time("returned_at").
			Optional().
			Nillable(),
	}
}

func (Loan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("book", Book.Type).
			Ref("loans").
			Unique().
			Required(),

		edge.From("member", Member.Type).
			Ref("loans").
			Unique().
			Required(),
	}
}
