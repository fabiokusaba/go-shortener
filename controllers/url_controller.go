package controllers

import (
	"go-url-shortener/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ShortenRequest struct {
	Url string `json:"url" binding:"required"`
}

func ShortenUrl(c *gin.Context) {
	var req ShortenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required or not valid"})
		return
	}

	shortened, err := services.CreateShortUrl(req.Url)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error occurred while shortening the URL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"original": shortened.OriginalUrl,
		"short":    shortened.ShortenedUrl,
	})
}
