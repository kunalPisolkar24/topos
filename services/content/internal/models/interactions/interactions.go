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

// PostInteraction is one user's view, like, or save of one post. At
// most one document exists per (user, post, kind) pair — the unique
// index is the repository's concern — so existence is the state:
// toggling a like off deletes its document. A document is never
// modified after insert.
type PostInteraction struct {
	ID        string    `bson:"_id"`
	UserID    string    `bson:"user_id"`
	PostID    string    `bson:"post_id"`
	Kind      Kind      `bson:"kind"`
	CreatedAt time.Time `bson:"created_at"`
}

// State is a user's view/like/save standing on one post, folded from
// whichever interaction documents exist for the pair. It is derived
// on read, never stored.
type State struct {
	Viewed bool
	Liked  bool
	Saved  bool
}
