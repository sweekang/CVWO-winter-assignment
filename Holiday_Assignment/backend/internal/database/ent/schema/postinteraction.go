package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type PostInteraction struct {
	ent.Schema
}

// Annotations maps the edge schema to the existing composite primary key.
func (PostInteraction) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "post_interactions"},
		field.ID("post_id", "user_id"),
	}
}

func (PostInteraction) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("post_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.Int16("vote").
			Default(0),
		field.Time("last_interacted").
			Default(time.Now),
	}
}

func (PostInteraction) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("post", Post.Type).
			Field("post_id").
			Unique().
			Required(),
		edge.To("user", User.Type).
			Field("user_id").
			Unique().
			Required(),
	}
}
