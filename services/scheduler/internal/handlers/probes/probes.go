// Package probes holds the dev probe handlers.
package probes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Health is the liveness probe; Ready is the readiness probe for the dev container.
func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func Ready(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ready"})
}
