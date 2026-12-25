package tags

type Tag struct {
	ID   string `bson:"_id"`
	Name string `bson:"name"`
}

type TagPage struct {
	Tags       []Tag  `json:"tags"`
	NextCursor string `json:"next_cursor"`
}

type CursorKey struct {
	Name string `json:"n"`
	ID   string `json:"i"`
}
