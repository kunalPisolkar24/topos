package boot

import (
	"net/http"

	"github.com/kunalPisolkar24/topos/services/content/graph"
	"github.com/kunalPisolkar24/topos/services/content/internal/config"
	ratelimit "github.com/kunalPisolkar24/topos/services/content/internal/handlers/middlewares/ratelimit"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/decorator"
	"github.com/kunalPisolkar24/topos/services/content/internal/platform/cache/lock"
	"github.com/kunalPisolkar24/topos/services/content/internal/router"
	svccache "github.com/kunalPisolkar24/topos/services/content/internal/services/cache"
	chatsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/chats"
	interactionsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/interactions"
	postsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
	tagsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/tags"
)

func newRouter(cfg config.Config, deps *dependencies) http.Handler {
	chatService := newChatService(cfg, deps)
	postService := newPostService(cfg, deps)
	tagService := newTagService(deps)
	interactionService := newInteractionService(deps)
	limits := ratelimit.Limits{
		Read:   cfg.RateLimitReadMax,
		Create: cfg.RateLimitCreateMax,
		Write:  cfg.RateLimitWriteMax,
	}
	rateLimiter := ratelimit.NewRateLimiter(deps.plane.Limiter, limits, deps.logger, deps.telemetry)
	gql := graph.NewServer(
		graph.NewResolver(chatService, postService, tagService, interactionService),
		graph.MiddlewareDeps{RateLimiter: rateLimiter, Telemetry: deps.telemetry, Timeout: rpcTimeout},
	)
	return router.New(router.Dependencies{
		Database:  deps.dbClient,
		GraphQL:   gql,
		Events:    deps.repo,
		Posts:     postService,
		APIKey:    cfg.APIKey,
		Telemetry: deps.telemetry,
		Logger:    deps.logger,
	})
}

func cacheConfig(cfg config.Config, deps *dependencies) decorator.Config {
	return decorator.Config{
		Store:        deps.plane.Store,
		Locker:       deps.plane.Locker,
		Policy:       lock.NewPolicy(cfg.LockTTL),
		Flights:      deps.plane.Flights,
		QueryTimeout: cfg.QueryTimeout,
		Telemetry:    deps.telemetry,
		Logger:       deps.logger,
	}
}

func newChatService(cfg config.Config, deps *dependencies) chatsvc.ChatService {
	cached := svccache.NewCachedChats(svccache.CachedChatsDependencies{Repo: deps.repo, Config: cacheConfig(cfg, deps)})
	return chatsvc.NewChatService(chatsvc.ChatDependencies{Chats: cached})
}

func newPostService(cfg config.Config, deps *dependencies) postsvc.PostService {
	cached := svccache.NewCachedPosts(svccache.CachedPostsDependencies{Repo: deps.repo, Config: cacheConfig(cfg, deps)})
	return postsvc.NewPostService(postsvc.PostDependencies{
		Posts:  cached,
		Tags:   deps.repo,
		Events: deps.repo,
		Tx:     deps.dbClient,
		Logger: deps.logger,
	})
}

func newTagService(deps *dependencies) tagsvc.TagService {
	return tagsvc.NewTagService(tagsvc.TagDependencies{Tags: deps.repo})
}

func newInteractionService(deps *dependencies) interactionsvc.InteractionService {
	return interactionsvc.NewInteractionService(interactionsvc.InteractionDependencies{Interactions: deps.repo, Events: deps.repo, Tx: deps.dbClient})
}
