package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Topic struct {
	ent.Schema
}

func (Topic) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.String("name").
			MaxRuneLen(50).
			NotEmpty(),
		field.String("description").
			MaxRuneLen(500).
			Optional().
			Nillable(),
		field.UUID("created_by", uuid.UUID{}),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Optional().
			Nillable(),
		field.Time("deleted_at").
			Optional().
			Nillable(),
		field.UUID("deleted_by", uuid.UUID{}).
			Optional().
			Nillable(),
	}
}

func (Topic) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("posts", Post.Type),
		edge.From("creator", User.Type).
			Ref("created_topics").
			Field("created_by").
			Unique().
			Required(),
		edge.From("deleter", User.Type).
			Ref("deleted_topics").
			Field("deleted_by").
			Unique(),
	}
}
