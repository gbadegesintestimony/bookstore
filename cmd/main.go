package main

import (
	"Bookstore/config"
	"Bookstore/database"
	"Bookstore/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	config.LoadEnv()
	database.Connect()

	r := gin.Default()

	routes.GetRoutes(r)

	port := config.GetEnv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on :%s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Printf("Failed to run server: %v\n", err)
	}

}
