package controllers

type ShortenRequest struct {
	Url string `json:"url" binding:"required"`
}
