package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type Comment struct {
	ent.Schema
}

func (Comment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.UUID("post_id", uuid.UUID{}),
		field.UUID("created_by", uuid.UUID{}),
		field.UUID("parent_comment_id", uuid.UUID{}).
			Optional().
			Nillable(),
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

func (Comment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("post", Post.Type).
			Ref("comments").
			Field("post_id").
			Unique().
			Required(),
		edge.From("creator", User.Type).
			Ref("created_comments").
			Field("created_by").
			Unique().
			Required(),
		edge.From("deleter", User.Type).
			Ref("deleted_comments").
			Field("deleted_by").
			Unique(),
		// Self-referencing parent/replies relationship
		edge.To("replies", Comment.Type).
			From("parent").
			Field("parent_comment_id").
			Unique(),
	}
}
