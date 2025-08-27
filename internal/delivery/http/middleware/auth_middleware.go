package middleware

import (
	"gotix/internal/model"

	"github.com/spf13/viper"

	"github.com/gin-gonic/gin"
)

func NewAuth(viper *viper.Viper) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		auth := &model.Auth{
			Username: "username",
			Email:    "email",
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
