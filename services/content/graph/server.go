package graph

import (
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
)

// NewServer builds the GraphQL HTTP handler: the generated executable
// schema over resolver, with the error presenter, panic recovery, and
// the field middleware chain (auth, rate limit, telemetry, timeout).
func NewServer(resolver *Resolver, deps MiddlewareDeps) http.Handler {
	server := handler.NewDefaultServer(NewExecutableSchema(Config{Resolvers: resolver}))
	server.SetErrorPresenter(PresentError)
	server.SetRecoverFunc(RecoverError)
	server.AroundFields(FieldMiddleware(deps))
	return withInteractionStateMemo(server)
}
