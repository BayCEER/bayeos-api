package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	mw "github.com/BayCEER/bayeos/bayeos-api/middleware"
	"github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/BayCEER/bayeos/bayeos-api/service"
	"github.com/BayCEER/bayeos/bayeos-api/strings"
	"github.com/gin-gonic/gin"
)

func (h *Handler) GetFavorites(c *gin.Context) {
	userID, ok := mw.AuthUserIDFromContext(c)
	if !ok {
		mw.AbortWithInternalError(c, "user id not found")
		return
	}
	access, ok := mw.NodeAccessFromContext(c)
	if !ok {
		mw.AbortWithUnauthorizedError(c, "unauthenticated")
		return
	}
	favorites, err := h.FavoriteService.GetFavorites(c.Request.Context(), userID, access)
	if err != nil {
		mw.AbortWithInternalError(c, "Failed to get favorites")
		return
	}
	c.JSON(http.StatusOK, favorites)
}

func (h *Handler) CreateFavorite(c *gin.Context) {
	userID, ok := mw.AuthUserIDFromContext(c)
	if !ok {
		mw.AbortWithInternalError(c, "user id not found")
		return
	}
	access, ok := mw.NodeAccessFromContext(c)
	if !ok {
		mw.AbortWithUnauthorizedError(c, "unauthenticated")
		return
	}

	jsonData, err := io.ReadAll(c.Request.Body)
	if err != nil {
		mw.AbortWithBadRequestError(c, "Could not read request body")
		return
	}
	if err := validateBody(jsonData, &model.FavoriteCreate{}); err != nil {
		mw.AbortWithBadRequestError(c, "Invalid request body")
		return
	}
	var cre model.FavoriteCreate
	if err := json.Unmarshal(jsonData, &cre); err != nil {
		mw.AbortWithBadRequestError(c, "Invalid request body")
		return
	}

	fav, err := h.FavoriteService.CreateFavorite(c.Request.Context(), userID, cre, access)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrFavoriteConflict):
			mw.Abort(c, mw.New(http.StatusConflict, "Conflict", "Favorite already exists"))
		case errors.Is(err, service.ErrFavoriteNotFound):
			mw.AbortWithNotFoundError(c, "FavoriteTarget", "id", "")
		case errors.Is(err, service.ErrFavoriteInvalidKind):
			mw.AbortWithBadRequestError(c, "Invalid favorite target")
		default:
			mw.AbortWithInternalError(c, "Failed to create favorite")
		}
		return
	}
	c.JSON(http.StatusCreated, fav)
}

func (h *Handler) DeleteFavorite(c *gin.Context) {
	userID, ok := mw.AuthUserIDFromContext(c)
	if !ok {
		mw.AbortWithInternalError(c, "user id not found")
		return
	}
	id, err := strings.ParseStringToInt32(c.Param("id"))
	if err != nil {
		mw.AbortWithBadRequestError(c, "Invalid id parameter")
		return
	}
	if err := h.FavoriteService.DeleteFavorite(c.Request.Context(), userID, id); err != nil {
		switch {
		case errors.Is(err, service.ErrFavoriteNotFound):
			mw.AbortWithNotFoundError(c, "Favorite", "id", c.Param("id"))
		default:
			mw.AbortWithInternalError(c, "Failed to delete favorite")
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Favorite deleted"})
}
