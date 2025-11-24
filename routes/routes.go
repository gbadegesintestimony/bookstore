package routes

import (
	"Bookstore/handlers"

	"github.com/gin-gonic/gin"
)

func GetRoutes(r *gin.Engine) {
	// api := r.Group("/api")
	// {
	// Author endpoints
	r.POST("/authors", handlers.CreateAuthor)
	r.GET("/authors", handlers.GetAuthors)
	r.GET("/authors/:id", handlers.GetAuthor)
	r.PUT("/authors/:id", handlers.UpdateAuthor)
	r.DELETE("/authors/:id", handlers.DeleteAuthor)

	// Books endpoints

	r.POST("/books", handlers.CreateBook)
	r.GET("/books", handlers.GetBooks)
	r.GET("/books/:id", handlers.GetBook)
	r.PUT("/books/:id", handlers.UpdateBook)
	r.DELETE("/books/:id", handlers.DeleteBook)
	// }
}
