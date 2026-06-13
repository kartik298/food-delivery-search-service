package main

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"food-delivery/search-service/elastic"
	"food-delivery/search-service/handlers"
)

func main() {
	elastic.Init()

	r := gin.Default()

	r.GET("/search/autocomplete", handlers.Autocomplete)
	r.GET("/search/restaurants", handlers.SearchRestaurants)
	r.GET("/search/menu", handlers.SearchMenu)
	r.POST("/search/index/restaurant", handlers.IndexRestaurant)
	r.POST("/search/index/menu", handlers.IndexMenuItem)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "search-service"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8086"
	}
	r.Run(":" + port)
}
