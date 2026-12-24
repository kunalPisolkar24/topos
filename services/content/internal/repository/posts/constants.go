package posts

const postsCollection = "posts"

// maxIDsPerQuery bounds a single $in query so a caller can never build
// an oversized query document or hydrate an unbounded result set.
const maxIDsPerQuery = 100
