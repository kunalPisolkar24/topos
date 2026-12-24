package chats

import "time"

type Role string

type Message struct {
	ID        string    `bson:"_id"`
	ChatID    string    `bson:"chat_id"`
	Role      Role      `bson:"role"`
	Content   string    `bson:"content"`
	CreatedAt time.Time `bson:"created_at"`
	// CitedPostIDs lists the posts an assistant answer was grounded on.
	// It is set on assistant messages only and stays empty on user messages.
	CitedPostIDs []string `bson:"cited_post_ids,omitempty"`
}

type Page struct {
	Messages   []Message `json:"messages"`
	NextCursor string    `json:"next_cursor"`
}

type CursorKey struct {
	ChatID string    `json:"chat_id"`
	T      time.Time `json:"t"`
	ID     string    `json:"i"`
}
