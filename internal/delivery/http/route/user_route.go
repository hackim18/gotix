package route

import "github.com/gin-gonic/gin"

func (c *RouteConfig) RegisterUserRoutes(rg *gin.RouterGroup) {
	user := rg.Group("/v1/users")

	user.POST("/register", c.UserController.Register)
	user.POST("/login", c.UserController.Login)
	user.POST("/refresh-token", c.UserController.RefreshToken)
	user.GET("/profile", c.AuthMiddleware, c.UserController.Profile)
	user.PATCH("/password", c.AuthMiddleware, c.UserController.ChangePassword)
}
