package handlers

import (
	"Bookstore/database"
	"Bookstore/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func CreateAuthor(c *gin.Context) {
	// Handler logic here
	var author models.Author
	if err := c.BindJSON(&author); err != nil {
		// c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if author.Name == "" {
		c.JSON(404, gin.H{"error": "Author name is required"})
		return
	}

	if err := database.DB.Create(&author).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create author", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, author)

}

func GetAuthors(c *gin.Context) {
	// Handler logic here
	var authors []models.Author
	if err := database.DB.Preload("Books").Find(&authors).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch authors", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, authors)
}

func GetAuthor(c *gin.Context) {
	// Handler logic here
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid author ID"})
		return
	}
	var author models.Author
	if err := database.DB.Preload("Books").First(&author, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "author not found", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, author)
}
func UpdateAuthor(c *gin.Context) {
	// Handler logic here
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid author ID"})
		return
	}
	var author models.Author
	if err := database.DB.First(&author, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "author not found", "detail": err.Error()})
		return
	}
	var updatedData models.Author
	if err := c.BindJSON(&updatedData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if updatedData.Name != "" {
		author.Name = updatedData.Name
	}
	if updatedData.Bio != "" {
		author.Bio = updatedData.Bio
	}
	if err := database.DB.Save(&author).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update author", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, author)

}
func DeleteAuthor(c *gin.Context) {
	// Handler logic here
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid author ID"})
		return
	}
	if err := database.DB.Delete(&models.Author{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete author", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "author deleted successfully"})
}
