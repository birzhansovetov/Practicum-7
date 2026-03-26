package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"bookstore/models"

	"github.com/gin-gonic/gin"
)

var (
	Books          = []models.Book{}
	Authors        = []models.Author{}
	Categories     = []models.Category{}
	NextBookID     = 1
	NextAuthorID   = 1
	NextCategoryID = 1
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

	filtered := make([]models.Book, 0)

	for _, book := range Books {
		match := true

		if categoryFilter != "" {
			categoryID := findCategoryIDByName(categoryFilter)
			if categoryID == 0 || book.CategoryID != categoryID {
				match = false
			}
		}

		if authorFilter != "" {
			authorID := findAuthorIDByName(authorFilter)
			if authorID == 0 || book.AuthorID != authorID {
				match = false
			}
		}

		if match {
			filtered = append(filtered, book)
		}
	}

	start := (page - 1) * limit
	if start >= len(filtered) {
		c.JSON(http.StatusOK, gin.H{
			"page":  page,
			"limit": limit,
			"total": len(filtered),
			"data":  []models.Book{},
		})
		return
	}

	end := start + limit
	if end > len(filtered) {
		end = len(filtered)
	}

	c.JSON(http.StatusOK, gin.H{
		"page":  page,
		"limit": limit,
		"total": len(filtered),
		"data":  filtered[start:end],
	})
}

func GetBookByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return
	}

	for _, book := range Books {
		if book.ID == id {
			c.JSON(http.StatusOK, book)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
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

	book.ID = NextBookID
	NextBookID++
	Books = append(Books, book)

	c.JSON(http.StatusCreated, book)
}

func UpdateBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return
	}

	var updatedBook models.Book
	if err := c.ShouldBindJSON(&updatedBook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if errMsg := validateBook(updatedBook); errMsg != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": errMsg})
		return
	}

	for i, book := range Books {
		if book.ID == id {
			updatedBook.ID = id
			Books[i] = updatedBook
			c.JSON(http.StatusOK, updatedBook)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}

func DeleteBook(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid book id"})
		return
	}

	for i, book := range Books {
		if book.ID == id {
			Books = append(Books[:i], Books[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "book deleted"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
}

func validateBook(book models.Book) string {
	if strings.TrimSpace(book.Title) == "" {
		return "title is required"
	}
	if book.AuthorID <= 0 {
		return "author_id is required"
	}
	if book.CategoryID <= 0 {
		return "category_id is required"
	}
	if book.Price < 0 {
		return "price must be at least 0"
	}
	if !authorExists(book.AuthorID) {
		return "author does not exist"
	}
	if !categoryExists(book.CategoryID) {
		return "category does not exist"
	}
	return ""
}

func authorExists(id int) bool {
	for _, author := range Authors {
		if author.ID == id {
			return true
		}
	}
	return false
}

func categoryExists(id int) bool {
	for _, category := range Categories {
		if category.ID == id {
			return true
		}
	}
	return false
}

func findAuthorIDByName(name string) int {
	for _, author := range Authors {
		if strings.EqualFold(author.Name, name) {
			return author.ID
		}
	}
	return 0
}

func findCategoryIDByName(name string) int {
	for _, category := range Categories {
		if strings.EqualFold(category.Name, name) {
			return category.ID
		}
	}
	return 0
}
