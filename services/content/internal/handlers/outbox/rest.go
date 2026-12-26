package outbox

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	eventmodels "github.com/kunalPisolkar24/topos/services/content/internal/models/events"
	eventsrepo "github.com/kunalPisolkar24/topos/services/content/internal/repository/events"
)

type REST struct {
	events eventsrepo.EventRepository
}

func NewREST(events eventsrepo.EventRepository) *REST {
	return &REST{events: events}
}

func (r *REST) Claim(c *gin.Context) {
	if r.events == nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnimplemented)
		return
	}
	var req claimRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrInvalidArgument)
		return
	}
	claimed, err := r.events.Claim(c.Request.Context(), eventsrepo.ClaimInput{
		ClaimedBy: req.ClaimedBy,
		Lease:     time.Duration(req.LeaseSeconds) * time.Second,
		Limit:     req.Limit,
	})
	if err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	events := make([]eventResponse, 0, len(claimed))
	for _, event := range claimed {
		events = append(events, eventFromModel(event))
	}
	c.JSON(http.StatusOK, claimResponse{Events: events})
}

func (r *REST) MarkPublished(c *gin.Context) {
	req, ok := r.bindMark(c)
	if !ok {
		return
	}
	if err := r.events.MarkPublished(c.Request.Context(), c.Param("id"), req.ClaimedBy); err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "status": string(eventmodels.OutboxStatusPublished)})
}

func (r *REST) MarkFailed(c *gin.Context) {
	req, ok := r.bindMark(c)
	if !ok {
		return
	}
	var cause error
	if req.Error != "" {
		cause = errors.New(req.Error)
	}
	if err := r.events.MarkFailed(c.Request.Context(), c.Param("id"), req.ClaimedBy, cause); err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "status": "failed_recorded"})
}

func (r *REST) Replay(c *gin.Context) {
	if r.events == nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnimplemented)
		return
	}
	if err := r.events.ResetForReplay(c.Request.Context(), c.Param("id")); err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "status": string(eventmodels.OutboxStatusPending)})
}

func (r *REST) bindMark(c *gin.Context) (markRequest, bool) {
	if r.events == nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnimplemented)
		return markRequest{}, false
	}
	var req markRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrInvalidArgument)
		return markRequest{}, false
	}
	return req, true
}
