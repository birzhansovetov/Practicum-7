package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"bookstore/config"
	"bookstore/models"

	"github.com/gin-gonic/gin"
)

func GetBooks(c *gin.Context) {
	categoryFilter := strings.TrimSpace(c.Query("category"))
	authorFilter := strings.TrimSpace(c.Query("author"))

	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "5"))
	if err != nil || limit < 1 {
		limit = 5
	}
	if limit > 100 {
		limit = 100
	}

	query := config.DB.Model(&models.Book{})

	if categoryFilter != "" {
		var category models.Category
		if err := config.DB.Where("LOWER(name) = LOWER(?)", categoryFilter).First(&category).Error; err != nil {
			c.JSON(http.StatusOK, gin.H{"page": page, "limit": limit, "total": 0, "data": []models.Book{}})
			return
		}
		query = query.Where("category_id = ?", category.ID)
	}

	if authorFilter != "" {
		var author models.Author
		if err := config.DB.Where("LOWER(name) = LOWER(?)", authorFilter).First(&author).Error; err != nil {
			c.JSON(http.StatusOK, gin.H{"page": page, "limit": limit, "total": 0, "data": []models.Book{}})
			return
		}
		query = query.Where("author_id = ?", author.ID)
	}

	var total int64
	query.Count(&total)

	var books []models.Book
	offset := (page - 1) * limit
	query.Offset(offset).Limit(limit).Find(&books)

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"total": total,
		"data":  books,
	})
}

func GetBookByID(c *gin.Context) {
	id := c.Param("id")

	var book models.Book
	if err := config.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	c.JSON(http.StatusOK, book)
}

func CreateBook(c *gin.Context) {
	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if errMsg := validateBook(book); errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	if err := config.DB.Create(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create book"})
		return
	}

	c.JSON(http.StatusCreated, book)
}

func UpdateBook(c *gin.Context) {
	id := c.Param("id")

	var existing models.Book
	if err := config.DB.First(&existing, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	var req models.Book
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if errMsg := validateBook(req); errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	existing.Title = req.Title
	existing.AuthorID = req.AuthorID
	existing.CategoryID = req.CategoryID
	existing.Price = req.Price

	if err := config.DB.Save(&existing).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update book"})
		return
	}

	c.JSON(http.StatusOK, existing)
}

func DeleteBook(c *gin.Context) {
	id := c.Param("id")

	var book models.Book
	if err := config.DB.First(&book, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
		return
	}

	if err := config.DB.Delete(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete book"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "book deleted"})
}

func validateBook(book models.Book) string {
	if strings.TrimSpace(book.Title) == "" {
		return "title is required"
	}
	if book.AuthorID == 0 {
		return "author_id is required"
	}
	if book.CategoryID == 0 {
		return "category_id is required"
	}
	if book.Price < 0 {
		return "price must be at least 0"
	}

	var author models.Author
	if err := config.DB.First(&author, book.AuthorID).Error; err != nil {
		return "author does not exist"
	}

	var category models.Category
	if err := config.DB.First(&category, book.CategoryID).Error; err != nil {
		return "category does not exist"
	}

	return ""
}
