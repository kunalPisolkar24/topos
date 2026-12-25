package graph

import (
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
)

func NewServer(resolver *Resolver, deps MiddlewareDeps) http.Handler {
	server := handler.NewDefaultServer(NewExecutableSchema(Config{Resolvers: resolver}))
	server.SetErrorPresenter(PresentError)
	server.SetRecoverFunc(RecoverError)
	server.AroundFields(FieldMiddleware(deps))
	return withInteractionStateMemo(server)
}
