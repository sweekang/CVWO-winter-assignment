package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New),
		field.String("username").
			MaxLen(30).
			NotEmpty(),
		field.String("password_hash").
			Sensitive().
			NotEmpty(),
		field.Int("role").
			Default(0),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("deleted_at").
			Optional().
			Nillable(),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("refresh_tokens", RefreshToken.Type),
		edge.To("created_topics", Topic.Type),
		edge.To("deleted_topics", Topic.Type),
		edge.To("created_posts", Post.Type),
		edge.To("deleted_posts", Post.Type),
		edge.To("created_comments", Comment.Type),
		edge.To("deleted_comments", Comment.Type),
		edge.From("interacted_posts", Post.Type).
			Ref("interacting_users").
			Through("post_interactions", PostInteraction.Type),
	}
}
