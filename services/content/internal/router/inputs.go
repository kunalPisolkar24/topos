package router

import (
	"net/http"

	"go.uber.org/zap"

	"github.com/kunalPisolkar24/topos/services/content/internal/platform/db"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/observability"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
	postsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
)

type Dependencies struct {
	Database  db.Database
	GraphQL   http.Handler
	Events    eventsrepo.EventRepository
	Posts     postsvc.PostService
	APIKey    string
	Telemetry observability.Telemetry
	Logger    *zap.Logger
}
