package tags

const tagsCollection = "tags"

// writeAttempts bounds the upsert race on a concurrently created tag.
const writeAttempts = 3
