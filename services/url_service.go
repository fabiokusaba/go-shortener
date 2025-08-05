package services

import (
	"go-url-shortener/config"
	"go-url-shortener/models"
	"go-url-shortener/utils"
)

func CreateShortUrl(originalUrl string) (models.Url, error) {
	shortCode := utils.GenerateShortCode(6)

	url := models.Url{
		OriginalUrl:  originalUrl,
		ShortenedUrl: shortCode,
	}

	result := config.DB.Create(&url)

	return url, result.Error
}
