package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type PostInteraction struct {
	ent.Schema
}

// Annotations tells Ent this table has no single "id" column in Postgres.
func (PostInteraction) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "post_interactions"},
	}
}

// Indexes defines the composite primary key (post_id, user_id).
func (PostInteraction) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("post_id", "user_id").
			Unique(),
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
		edge.From("post", Post.Type).
			Ref("interactions").
			Field("post_id").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("post_interactions").
			Field("user_id").
			Unique().
			Required(),
	}
}
