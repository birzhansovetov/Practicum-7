package main

import (
	"bookstore/config"
	"bookstore/handlers"
	"bookstore/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	r := gin.Default()

	r.POST("/auth/register", handlers.Register)
	r.POST("/auth/login", handlers.Login)

	r.GET("/books", handlers.GetBooks)
	r.POST("/books", handlers.CreateBook)
	r.GET("/books/:id", handlers.GetBookByID)
	r.PUT("/books/:id", handlers.UpdateBook)
	r.DELETE("/books/:id", handlers.DeleteBook)

	r.GET("/authors", handlers.GetAuthors)
	r.POST("/authors", handlers.CreateAuthor)

	r.GET("/categories", handlers.GetCategories)
	r.POST("/categories", handlers.CreateCategory)

	authGroup := r.Group("/")
	authGroup.Use(middleware.AuthMiddleware())
	{
		authGroup.GET("/books/favorites", handlers.GetFavoriteBooks)
		authGroup.PUT("/books/:id/favorites", handlers.AddBookToFavorites)
		authGroup.DELETE("/books/:id/favorites", handlers.RemoveBookFromFavorites)
	}

	r.Run(":8080")
}
