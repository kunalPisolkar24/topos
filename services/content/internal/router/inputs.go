package router

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
)

type Dependencies struct {
	Database  db.Database
	GraphQL   http.Handler
	APIKey    string
	Telemetry observability.Telemetry
	Logger    *zap.Logger
}
