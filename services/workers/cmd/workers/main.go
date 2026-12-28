package main

import (
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/workers/internal/app/boot"
)

func main() {
	if boot.IsLambdaEnvironment() {
		lambda.Start(boot.LambdaHandler())
		return
	}
	if err := boot.Run(); err != nil {
		zap.L().Error("boot failed", zap.Error(err))
		_ = zap.L().Sync()
		os.Exit(1)
	}
}
