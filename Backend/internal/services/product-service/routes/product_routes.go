package routes

import (
	"MS-MS/internal/services/product-service/controllers"

	"github.com/gin-gonic/gin"
)

func ProductRoutes() *gin.Engine {

	r := gin.Default()

	product := r.Group("/product")
	{
		product.GET("/all", controllers.GetAllProducts)
		product.GET("/", controllers.GetProductWithFallback)
		product.GET("/categories", controllers.GetAllCategories)
	}

	return r
}
