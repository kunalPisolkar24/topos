package main

import (
	"os"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/app/boot"
)

func main() {
	if err := boot.Run(); err != nil {
		zap.L().Error("boot failed", zap.Error(err))
		_ = zap.L().Sync()
		os.Exit(1)
	}
}
