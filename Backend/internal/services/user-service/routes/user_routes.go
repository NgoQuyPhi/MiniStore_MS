package routes

import (
	"MS-MS/internal/gateway/middleware"
	"MS-MS/internal/services/user-service/controllers"

	"github.com/gin-gonic/gin"
)

func UserRoutes() *gin.Engine {

	r := gin.Default()

	user := r.Group("/user")
	user.POST("/register", controllers.Register)
	user.Use(middleware.SessionMiddleware())
	{
		user.GET("/all", middleware.AdminOnlyMiddleWare(), controllers.GetProfile)
		user.GET("/", controllers.GetUser)
		user.PUT("/users", controllers.UpdateUser)
		user.PUT("/change-password", controllers.ChangePassword)
	}
	return r

}
