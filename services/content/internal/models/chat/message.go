package chat

import "time"

type Role string

type Message struct {
	ID        string    `bson:"_id"`
	ChatID    string    `bson:"chat_id"`
	Role      Role      `bson:"role"`
	Content   string    `bson:"content,omitempty"`
	Analysis  *Analysis `bson:"analysis,omitempty"`
	CreatedAt time.Time `bson:"created_at"`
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
