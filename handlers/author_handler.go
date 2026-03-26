package handlers

import (
	"net/http"
	"strings"

	"bookstore/models"

	"github.com/gin-gonic/gin"
)

func GetAuthors(c *gin.Context) {
	c.JSON(http.StatusOK, Authors)
}

func CreateAuthor(c *gin.Context) {
	var author models.Author

	if err := c.ShouldBindJSON(&author); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	if strings.TrimSpace(author.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name is required"})
		return
	}

	author.ID = NextAuthorID
	NextAuthorID++
	Authors = append(Authors, author)

	c.JSON(http.StatusCreated, author)
}
