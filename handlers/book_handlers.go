package handlers

import (
	"Bookstore/database"
	"Bookstore/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreateBook(c *gin.Context) {
	// Handler logic here
	var book models.Book
	if err := c.BindJSON(&book); err != nil {
		// c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if book.Title == "" {
		c.JSON(404, gin.H{"error": "Book title is required"})
		return
	}
	if err := database.DB.Create(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create book", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, book)
}

func GetBooks(c *gin.Context) {
	// Handler logic here
	var books []models.Book
	authorID := c.Query("author_id")
	query := database.DB
	if authorID != "" {
		query = query.Where("author_id = ?", authorID)
	}

	if err := database.DB.Preload("Author").Find(&books).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch books", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, books)
}

func GetBook(c *gin.Context) {
	// Handler logic here
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book ID"})
		return
	}
	var book models.Book
	if err := database.DB.Preload("Author").First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, book)
}

func UpdateBook(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var book models.Book
	if err := database.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}
	var req models.Book
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	if req.Title != "" {
		book.Title = req.Title

	}
	if req.Content != "" {
		book.Content = req.Content
	}
	if req.Publisher != "" {
		book.Publisher = req.Publisher
	}
	if req.Year != 0 {
		book.Year = req.Year
	}
	if req.ISBN != "" {
		book.ISBN = req.ISBN
	}
	if req.AuthorID != nil {
		book.AuthorID = req.AuthorID
	}
	if err := database.DB.Save(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update book", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, book)

}

func DeleteBook(c *gin.Context) {
	// Handler logic here
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book ID"})
		return
	}
	if err := database.DB.Delete(&models.Book{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete book", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "book deleted successfully"})
}
