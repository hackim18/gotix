package middleware

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/entity"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewAdminMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		val, exists := ctx.Get("auth")
		if !exists {
			res := utils.FailedResponse(ctx, http.StatusUnauthorized, constants.ErrUnauthorized, nil)
			ctx.AbortWithStatusJSON(res.StatusCode, res)
			return
		}

		auth, ok := val.(*model.Auth)
		if !ok || auth == nil {
			res := utils.FailedResponse(ctx, http.StatusUnauthorized, constants.ErrUnauthorized, nil)
			ctx.AbortWithStatusJSON(res.StatusCode, res)
			return
		}

		if auth.Role != entity.RoleAdmin {
			res := utils.FailedResponse(ctx, http.StatusForbidden, constants.ErrUnauthorized, nil)
			ctx.AbortWithStatusJSON(res.StatusCode, res)
			return
		}

		ctx.Next()
	}
}
