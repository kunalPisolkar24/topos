package chats

import "time"

type Chat struct {
	ID        string    `bson:"_id"`
	UserID    string    `bson:"user_id"`
	Title     string    `bson:"title"`
	CreatedAt time.Time `bson:"created_at"`
	UpdatedAt time.Time `bson:"updated_at"`
}

type ChatSummary struct {
	ID        string    `bson:"_id"`
	Title     string    `bson:"title"`
	UpdatedAt time.Time `bson:"updated_at"`
}

type ChatListPage struct {
	Chats      []ChatSummary `json:"chats"`
	NextCursor string        `json:"next_cursor"`
}

type ListCursorKey struct {
	T  time.Time `json:"t"`
	ID string    `json:"i"`
}
