package main

import (
	"quiz-golang-sanber/controllers"
	"quiz-golang-sanber/database"
	"quiz-golang-sanber/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Connect DB
	database.ConnectDB()

	// 2. Init Router
	r := gin.Default()

	// 3. Setup Basic Auth Middleware
	auth := middleware.BasicAuth()

	// 4. Routes
	api := r.Group("/api")
    {
        // Routes Categories 
        categories := api.Group("/categories")
        categories.Use(auth)
        {
            categories.GET("", controllers.GetAllCategories)
            categories.POST("", controllers.CreateCategory)
            categories.GET("/:id", controllers.GetCategoryByID)
            categories.PUT("/:id", controllers.UpdateCategory)
            categories.DELETE("/:id", controllers.DeleteCategory)
            categories.GET("/:id/books", controllers.GetBooksByCategory)
        }

        // Routes Books (Protected by Basic Auth)
        books := api.Group("/books")
        books.Use(auth)
        {
            books.GET("", controllers.GetAllBooks)
            books.POST("", controllers.CreateBook)
            books.GET("/:id", controllers.GetBookByID)
            books.PUT("/:id", controllers.UpdateBook)
            books.DELETE("/:id", controllers.DeleteBook)
        }
    }

    r.Run(":8080") 
}