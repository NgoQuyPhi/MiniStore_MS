package routes

import (
	"MS-MS/internal/services/auth-service/controllers"

	"github.com/gin-gonic/gin"
)

func AuthRoutes() *gin.Engine {

	r := gin.Default()

	auth := r.Group("/auth")
	auth.GET("/check", controllers.CheckAuthStatus)

	{
		auth.POST("/login", controllers.Login)
		auth.POST("/logout", controllers.Logout)
		auth.POST("/register", controllers.Register)
	}

	return r
}
