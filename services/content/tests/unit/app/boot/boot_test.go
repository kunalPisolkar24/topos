package boot_test

import (
	"strings"
	"testing"

	"github.com/kunalPisolkar24/detectAI/services/chats/internal/app/boot"
)

func TestRunRejectsInvalidDeploymentFlick(t *testing.T) {
	t.Setenv("ENV_TYPE", "invalid")

	err := boot.Run()
	if err == nil || !strings.Contains(err.Error(), "boot: deployment flick:") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunRejectsInvalidConfig(t *testing.T) {
	t.Setenv("ENV_TYPE", "dev")
	t.Setenv("PORT", "not-a-port")

	err := boot.Run()
	if err == nil || !strings.Contains(err.Error(), "boot: load config:") {
		t.Fatalf("unexpected error: %v", err)
	}
}
