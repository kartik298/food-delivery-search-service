package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"food-delivery/search-service/elastic"
)

func Autocomplete(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "q is required"})
		return
	}
	results, err := elastic.Autocomplete(q)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"suggestions": results})
}

func SearchRestaurants(c *gin.Context) {
	q := c.Query("q")
	cuisine := c.Query("cuisine")
	priceRange := c.Query("price_range")
	lat := c.Query("lat")
	lng := c.Query("lng")
	radiusKm := c.Query("radius_km")
	minRating, _ := strconv.ParseFloat(c.DefaultQuery("min_rating", "0"), 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	from := (page - 1) * limit

	results, err := elastic.SearchRestaurants(q, cuisine, priceRange, minRating, lat, lng, radiusKm, from, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": results, "page": page, "limit": limit})
}

func SearchMenu(c *gin.Context) {
	q := c.Query("q")
	if q == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "q is required"})
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	from := (page - 1) * limit

	results, err := elastic.SearchMenu(q, from, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": results, "page": page, "limit": limit})
}

func IndexRestaurant(c *gin.Context) {
	var doc map[string]interface{}
	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := elastic.IndexRestaurant(doc); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"indexed": true})
}

func IndexMenuItem(c *gin.Context) {
	var doc map[string]interface{}
	if err := c.ShouldBindJSON(&doc); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := elastic.IndexMenuItem(doc); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"indexed": true})
}
