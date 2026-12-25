package interactions

import "time"

type Kind string

const (
	KindView Kind = "view"
	KindLike Kind = "like"
	KindSave Kind = "save"
)

func (k Kind) Valid() bool {
	switch k {
	case KindView, KindLike, KindSave:
		return true
	default:
		return false
	}
}

type PostInteraction struct {
	ID        string    `bson:"_id"`
	UserID    string    `bson:"user_id"`
	PostID    string    `bson:"post_id"`
	Kind      Kind      `bson:"kind"`
	CreatedAt time.Time `bson:"created_at"`
}

type State struct {
	Viewed bool
	Liked  bool
	Saved  bool
}
