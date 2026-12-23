package boot

import (
	"context"

	"go.uber.org/zap"
)

type closer struct {
	name  string
	close func(context.Context) error
}

type lifecycle struct {
	closers []closer
	logger  *zap.Logger
}

func newLifecycle(logger *zap.Logger) *lifecycle {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &lifecycle{logger: logger}
}

func (l *lifecycle) add(name string, close func(context.Context) error) {
	l.closers = append(l.closers, closer{name: name, close: close})
}

func (l *lifecycle) drain() {
	ctx, cancel := context.WithTimeout(context.Background(), disconnectBudget)
	defer cancel()
	for i := len(l.closers) - 1; i >= 0; i-- {
		if err := l.closers[i].close(ctx); err != nil {
			l.logger.Error(l.closers[i].name+" disconnect", zap.Error(err))
		}
	}
}
