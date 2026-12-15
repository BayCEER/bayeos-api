package handler

import (
	"net/http"

	mw "github.com/BayCEER/bayeos/bayeos-api/middleware"
	"github.com/gin-gonic/gin"
)

func (h *Handler) GetAllImages(c *gin.Context) {
	images, err := h.ImageService.GetAllImages(c.Request.Context())
	if err != nil {
		mw.AbortWithInternalError(c, "Failed to load images")
		return
	}

	// The response is identical for every authenticated user. Keep it in the
	// browser's private cache only; a shared cache could serve it to a client
	// that never passed the authentication middleware.
	c.Header("Cache-Control", "private, max-age=86400")
	c.JSON(http.StatusOK, images)
}
