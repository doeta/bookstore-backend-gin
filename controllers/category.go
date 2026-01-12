package controllers

import (
	"net/http"
	"quiz-golang-sanber/database"
	"quiz-golang-sanber/models"
	"time"

	"github.com/gin-gonic/gin"
)

func GetAllCategories(c *gin.Context) {
	var categories []models.Category
	rows, err := database.DbConnection.Query("SELECT id, name, created_at, created_by, modified_at, modified_by FROM categories")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var cat models.Category
		err := rows.Scan(&cat.ID, &cat.Name, &cat.CreatedAt, &cat.CreatedBy, &cat.ModifiedAt, &cat.ModifiedBy)
		if err != nil {
			continue
		}
		categories = append(categories, cat)
	}
	c.JSON(http.StatusOK, categories)
}

func CreateCategory(c *gin.Context) {
	var input models.Category
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sqlStatement := `
	INSERT INTO categories (name, created_at, created_by, modified_at, modified_by)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id`

	id := 0
	now := time.Now()
	user := "admin" 

	err := database.DbConnection.QueryRow(sqlStatement,
		input.Name, now, user, now, user,
	).Scan(&id)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	input.ID = id
	input.CreatedAt = now
	input.CreatedBy = user
	input.ModifiedAt = now
	input.ModifiedBy = user
	
	c.JSON(http.StatusOK, input)
}

func GetCategoryByID(c *gin.Context) {
	id := c.Param("id")
	var cat models.Category
	sqlStatement := "SELECT id, name, created_at, created_by, modified_at, modified_by FROM categories WHERE id = $1"
	err := database.DbConnection.QueryRow(sqlStatement, id).Scan(
		&cat.ID, &cat.Name, &cat.CreatedAt, &cat.CreatedBy, &cat.ModifiedAt, &cat.ModifiedBy,
	)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "category not found"})
		return
	}
	c.JSON(http.StatusOK, cat)
}

func UpdateCategory(c *gin.Context) {
	id := c.Param("id")
	var input models.Category
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if exists
	var temp int
	errCheck := database.DbConnection.QueryRow("SELECT id FROM categories WHERE id = $1", id).Scan(&temp)
	if errCheck != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	sqlStatement := `UPDATE categories SET name = $1, modified_at = $2, modified_by = $3 WHERE id = $4`
	_, err := database.DbConnection.Exec(sqlStatement, input.Name, time.Now(), "admin", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "category updated"})
}

func DeleteCategory(c *gin.Context) {
	id := c.Param("id")
	
	var temp int
	errCheck := database.DbConnection.QueryRow("SELECT id FROM categories WHERE id = $1", id).Scan(&temp)
	if errCheck != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Category not found"})
		return
	}

	sqlStatement := `DELETE FROM categories WHERE id = $1`
	_, err := database.DbConnection.Exec(sqlStatement, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "category deleted"})
}

func GetBooksByCategory(c *gin.Context) {
	id := c.Param("id")
	var books []models.Book
	sqlStatement := "SELECT id, title, category_id, description, image_url, release_year, price, total_page, thickness, created_at, created_by, modified_at, modified_by FROM books WHERE category_id = $1"
	
	rows, err := database.DbConnection.Query(sqlStatement, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var b models.Book
		err := rows.Scan(&b.ID, &b.Title, &b.CategoryID, &b.Description, &b.ImageURL, &b.ReleaseYear, &b.Price, &b.TotalPage, &b.Thickness, &b.CreatedAt, &b.CreatedBy, &b.ModifiedAt, &b.ModifiedBy)
		if err != nil {
			continue
		}
		books = append(books, b)
	}
	c.JSON(http.StatusOK, books)
}
