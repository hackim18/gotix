package middleware

import (
	"github.com/hackim18/gotix/internal/constants"
	"github.com/hackim18/gotix/internal/model"
	"github.com/hackim18/gotix/internal/usecase"
	"github.com/hackim18/gotix/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func NewAuth(userUseCase *usecase.UserUseCase) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		request := &model.VerifyUserRequest{Token: ctx.GetHeader("Authorization")}
		if request.Token == "" {
			request.Token = "NOT_FOUND"
		}

		auth, err := userUseCase.Verify(ctx, request)
		if err != nil {
			res := utils.FailedResponse(ctx, http.StatusUnauthorized, constants.InvalidToken, err)
			ctx.AbortWithStatusJSON(res.StatusCode, res)
			return
		}

		ctx.Set("auth", auth)

		ctx.Next()
	}
}

func GetUser(c *gin.Context) *model.Auth {
	if val, exists := c.Get("auth"); exists {
		return val.(*model.Auth)
	}
	return nil
}
