package main

import (
	"go-url-shortener/config"
	"go-url-shortener/models"
	"go-url-shortener/routes"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(&models.Url{})

	r := routes.SetupRoute()

	r.Run()
}
