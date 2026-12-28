package posts

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kunalPisolkar24/topos/services/content/internal/handlers/apierrors"
	postsvc "github.com/kunalPisolkar24/topos/services/content/internal/services/posts"
)

type REST struct {
	posts postsvc.PostService
}

func NewREST(posts postsvc.PostService) *REST {
	return &REST{posts: posts}
}

func (r *REST) Get(c *gin.Context) {
	if r.posts == nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnimplemented)
		return
	}
	post, err := r.posts.GetPost(c.Request.Context(), c.Param("id"))
	if err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	c.JSON(http.StatusOK, postFromModel(post))
}

func (r *REST) SetSummary(c *gin.Context) {
	if r.posts == nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnimplemented)
		return
	}
	var req setSummaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrInvalidArgument)
		return
	}
	applied, err := r.posts.SetSummary(c.Request.Context(), c.Param("id"), postsvc.SetSummaryInput{
		Summary:       req.Summary,
		BaseUpdatedAt: req.BaseUpdatedAt,
	})
	if err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	c.JSON(http.StatusOK, summaryResponse{ID: c.Param("id"), Applied: applied})
}

func (r *REST) MarkSummaryFailed(c *gin.Context) {
	if r.posts == nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrUnimplemented)
		return
	}
	var req markSummaryFailedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.WriteREST(c.Writer, apierrors.ErrInvalidArgument)
		return
	}
	applied, err := r.posts.MarkSummaryFailed(c.Request.Context(), c.Param("id"), postsvc.MarkSummaryFailedInput{
		BaseUpdatedAt: req.BaseUpdatedAt,
	})
	if err != nil {
		apierrors.WriteREST(c.Writer, err)
		return
	}
	c.JSON(http.StatusOK, summaryResponse{ID: c.Param("id"), Applied: applied})
}
