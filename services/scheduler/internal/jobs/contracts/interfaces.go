// Package contracts holds the vocabulary shared by the scheduled jobs and their callers.
package contracts

import "context"

// Poster is the outbound seam a job posts through; usersclient.Client satisfies it.
type Poster interface {
	Post(ctx context.Context, path string, body any) ([]byte, error)
}

// Job is one HTTP call against the users service.
type Job interface {
	Name() string
	Run(ctx context.Context, client Poster, params Parameters) (Result, error)
}
