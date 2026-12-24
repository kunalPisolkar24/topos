package interactions

const interactionsCollection = "post_interactions"

// writeAttempts bounds the upsert race on a concurrently recorded
// interaction.
const writeAttempts = 3
