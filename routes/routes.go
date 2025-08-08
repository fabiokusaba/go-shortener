package routes

import (
	"go-url-shortener/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoute() *gin.Engine {
	router := gin.Default()

	router.POST("/shorten", controllers.ShortenUrl)
	router.GET("/:short", controllers.RedirectToOriginal)

	return router
}
