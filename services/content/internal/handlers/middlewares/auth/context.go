package auth

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ownerIDContextKey struct{}
type headerContextKey struct{}
type remoteAddrContextKey struct{}

// OwnerFrom reads the owner id the GraphQL field middleware put on the
// context; the second result is false when no owner was authenticated.
func OwnerFrom(ctx context.Context) (string, bool) {
	ownerID, ok := ctx.Value(ownerIDContextKey{}).(string)
	if !ok || ownerID == "" {
		return "", false
	}
	return ownerID, true
}

// WithOwner carries the authenticated owner id on the context.
func WithOwner(ctx context.Context, ownerID string) context.Context {
	return context.WithValue(ctx, ownerIDContextKey{}, ownerID)
}

// WithRequestContext carries the HTTP header and peer address into a
// context that outlives the Gin handler (the GraphQL field middleware).
func WithRequestContext(ctx context.Context, header http.Header, remoteAddr string) context.Context {
	ctx = context.WithValue(ctx, headerContextKey{}, header)
	return context.WithValue(ctx, remoteAddrContextKey{}, remoteAddr)
}

func HeaderFrom(ctx context.Context) http.Header {
	header, _ := ctx.Value(headerContextKey{}).(http.Header)
	return header
}

func RemoteAddrFrom(ctx context.Context) string {
	addr, _ := ctx.Value(remoteAddrContextKey{}).(string)
	return addr
}

// HeaderMiddleware stores the request header and peer address on the
// context for the GraphQL field middleware that runs after Gin.
func HeaderMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := WithRequestContext(c.Request.Context(), c.Request.Header, c.Request.RemoteAddr)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
