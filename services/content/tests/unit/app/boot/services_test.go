package boot_test

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/app/boot"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/config"
	"github.com/kunalPisolkar24/detectAI/services/chats/internal/platform/observability"
)

func TestNewChatService(t *testing.T) {
	deps := &boot.Dependencies{Obs: observability.NullTelemetry{}}
	service := boot.NewChatService(config.Config{LockTTL: 10 * time.Second}, deps)
	if service == nil {
		t.Fatal("nil chat service")
	}
}

func TestNewRouter(t *testing.T) {
	deps := &boot.Dependencies{Obs: observability.NullTelemetry{}}
	handler := boot.NewRouter(config.Config{LockTTL: 10 * time.Second}, deps)
	if handler == nil {
		t.Fatal("nil handler")
	}
	if _, ok := handler.(*gin.Engine); !ok {
		t.Fatalf("handler = %T; want *gin.Engine", handler)
	}
}
