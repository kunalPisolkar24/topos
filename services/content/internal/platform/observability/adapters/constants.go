package adapters

import "time"

// flushTimeout caps every single flush inside the server's drain window.
const flushTimeout = 5 * time.Second

const exportInterval = 15 * time.Second
