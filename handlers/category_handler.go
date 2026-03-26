package handlers

import (
	"net/http"
	"strings"

	"bookstore/models"

	"github.com/gin-gonic/gin"
)

func GetCategories(c *gin.Context) {
	c.JSON(http.StatusOK, Categories)
}

func CreateCategory(c *gin.Context) {
	var category models.Category

	if err := c.ShouldBindJSON(&category); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if strings.TrimSpace(category.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	category.ID = NextCategoryID
	NextCategoryID++
	Categories = append(Categories, category)

	c.JSON(http.StatusCreated, category)
}
