package posts

// Bounds are byte caps, as in the legacy service: the title cap keeps
// generated slugs well under Mongo's 1024-byte index key limit, and
// the body cap stays far below the 16MB BSON document limit.
const (
	MaxTitleLen = 200
	MaxBodyLen  = 1 << 20 // 1 MiB

	DefaultPostsLimit = 50
	MaxPostsLimit     = 200

	// DefaultPage is the first page; MaxPage caps the page number, which
	// bounds the skip offset and the list cache-key space.
	DefaultPage = 1
	MaxPage     = 1000
)
