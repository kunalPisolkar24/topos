package adapters

import "time"

// FlushTimeout caps every single flush inside the server's drain window.
const FlushTimeout = 5 * time.Second

const exportInterval = 15 * time.Second

const meterName = "scheduler"
