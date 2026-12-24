package tags

const (
	// MaxTagLen bounds one tag name in bytes, matching the legacy post
	// validation. Byte caps keep tag and slug sizes predictable in indexes.
	MaxTagLen   = 64
	MaxTagCount = 20

	DefaultTagsLimit = 50
	MaxTagsLimit     = 200
)
