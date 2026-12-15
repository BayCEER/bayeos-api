package middleware

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"github.com/BayCEER/bayeos/bayeos-api/model"
	"github.com/gin-gonic/gin"
)

func UserPermissionCheck() gin.HandlerFunc {
	return func(c *gin.Context) {

		user, exists := AuthUserFromContext(c)
		if !exists {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		// Target from path set by middleware
		uID, exists := UserIDFromContext(c)
		if !exists {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}

		// Permission check
		if !(user.SuperUser || user.ID == uID) {
			c.AbortWithStatus(http.StatusForbidden)
			return
		}

		c.Next()

	}
}

type GroupMemberAccessService interface {
	GetGroupMemberRole(ctx context.Context, groupID int32, userID int32) (model.GroupMemberRole, error)
}

func GroupMemberAccessCheck(s GroupMemberAccessService, requireAdmin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, exists := AuthUserFromContext(c)
		if !exists {
			AbortWithUnauthorizedError(c, "Unauthenticated")
			return
		}
		if user.SuperUser {
			c.Next()
			return
		}

		groupID, exists := GroupIDFromContext(c)
		if !exists {
			AbortWithInternalError(c, "GroupID not found")
			return
		}

		role, err := s.GetGroupMemberRole(c.Request.Context(), groupID, user.ID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				AbortWithForbiddenError(c, "Missing privileges")
				return
			}
			AbortWithInternalError(c, "Failed to resolve group membership")
			return
		}
		if requireAdmin && role != model.GROUP_MEMBER_ROLE_ADMIN {
			AbortWithForbiddenError(c, "Missing privileges")
			return
		}

		c.Next()
	}
}
