package routes

import (
	"MS-MS/internal/gateway/middleware"
	controllers "MS-MS/internal/services/cart-service/controller"

	"github.com/gin-gonic/gin"
)

func CartRoutes(r *gin.Engine) {
	protected := r.Group("/cart")

	protected.Use(middleware.SessionMiddleware()) // kiểm tra session từ Redis
	{
		protected.GET("/", controllers.GetCart)
		protected.POST("/", controllers.AddToCart)
		protected.PUT("/upd", controllers.UpdateCartItem)
		protected.DELETE("/del", controllers.DeleteCartItem)
		protected.DELETE("/clear", controllers.ClearCart)
	}
}
