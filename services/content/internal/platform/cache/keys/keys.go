package keys

func DataKey(resource string) string {
	return prefix + resource
}

func RateLimitKey(ownerID, scope string) string {
	return prefix + rateLimitSegment + ownerID + ":" + scope
}

func LockKey(resource string) string {
	return prefix + lockSegment + resource
}

func FlightKey(kind, resource string) string {
	return prefix + flightSegment + kind + ":" + resource
}

func MissKey(resource string) string {
	return prefix + missSegment + resource
}

func ChatResource(chatID string) string {
	return "chat:" + chatID
}

func ChatHeadResource(chatID string) string {
	return "chat:" + chatID + ":head"
}

func OwnerChatsResource(ownerID string) string {
	return "user:" + ownerID + ":chats"
}

// ChatLookupResource is scoped by owner because ownership is part of the
// lookup: a foreign owner's not-found must never hide a chat from its owner.
func ChatLookupResource(ownerID, chatID string) string {
	return "user:" + ownerID + ":chat:" + chatID
}

func PostResource(postID string) string {
	return "post:" + postID
}

func PostSlugResource(slug string) string {
	return "post:slug:" + slug
}

func LatestPostsResource() string {
	return "posts:latest"
}

func AuthorPostsResource(authorID string) string {
	return "user:" + authorID + ":posts"
}

func TagPostsResource(tag string) string {
	return "tag:" + tag + ":posts"
}
