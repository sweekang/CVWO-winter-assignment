package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Post struct {
	ent.Schema
}

func (Post) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.UUID("topic_id", uuid.UUID{}),
		field.UUID("created_by", uuid.UUID{}),
		field.String("title").
			MaxRuneLen(300).
			NotEmpty(),
		field.String("content").
			NotEmpty(),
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

func (Post) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("comments", Comment.Type),
		edge.To("interacting_users", User.Type).
			Through("interactions", PostInteraction.Type),
		edge.From("topic", Topic.Type).
			Ref("posts").
			Field("topic_id").
			Unique().
			Required(),
		edge.From("creator", User.Type).
			Ref("created_posts").
			Field("created_by").
			Unique().
			Required(),
		edge.From("deleter", User.Type).
			Ref("deleted_posts").
			Field("deleted_by").
			Unique(),
	}
}
