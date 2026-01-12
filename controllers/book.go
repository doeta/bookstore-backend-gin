package controllers

import (
	"net/http"
	"quiz-golang-sanber/database"
	"quiz-golang-sanber/models"
	"time"

	"github.com/gin-gonic/gin"
)

func GetAllBooks(c *gin.Context) {
    var books []models.Book
    rows, err := database.DbConnection.Query("SELECT id, title, category_id, description, image_url, release_year, price, total_page, thickness, created_at, created_by, modified_at, modified_by FROM books")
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

func CreateBook(c *gin.Context) {
    var input models.Book
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // LOGIC 1: Validasi Tahun 
    if input.ReleaseYear < 1980 || input.ReleaseYear > 2024 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Release Year harus antara 1980 - 2024"})
        return
    }

    // LOGIC 2: Hitung Thickness 
    if input.TotalPage > 100 {
        input.Thickness = "tebal"
    } else {
        input.Thickness = "tipis"
    }

    // Query Insert
    sqlStatement := `
    INSERT INTO books (title, category_id, description, image_url, release_year, price, total_page, thickness, created_at, created_by, modified_at, modified_by)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
    RETURNING id`

    id := 0
    now := time.Now()
    user := "admin"

    err := database.DbConnection.QueryRow(sqlStatement, 
        input.Title, input.CategoryID, input.Description, input.ImageURL, 
        input.ReleaseYear, input.Price, input.TotalPage, input.Thickness, 
        now, user, now, user,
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

func GetBookByID(c *gin.Context) {
    id := c.Param("id")
    var b models.Book
    sqlStatement := "SELECT id, title, category_id, description, image_url, release_year, price, total_page, thickness, created_at, created_by, modified_at, modified_by FROM books WHERE id = $1"
    err := database.DbConnection.QueryRow(sqlStatement, id).Scan(
        &b.ID, &b.Title, &b.CategoryID, &b.Description, &b.ImageURL, &b.ReleaseYear, &b.Price, &b.TotalPage, &b.Thickness, &b.CreatedAt, &b.CreatedBy, &b.ModifiedAt, &b.ModifiedBy,
    )
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
        return
    }
    c.JSON(http.StatusOK, b)
}

func UpdateBook(c *gin.Context) {
    id := c.Param("id")
    var input models.Book
    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Check if exists
    var temp int
    errCheck := database.DbConnection.QueryRow("SELECT id FROM books WHERE id = $1", id).Scan(&temp)
    if errCheck != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
        return
    }

    // LOGIC 1: Validation Release Year (Same as Create)
    if input.ReleaseYear < 1980 || input.ReleaseYear > 2024 {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Release Year harus antara 1980 - 2024"})
        return
    }
    // LOGIC 2: Thickness (Same as Create)
    if input.TotalPage > 100 {
        input.Thickness = "tebal"
    } else {
        input.Thickness = "tipis"
    }

    sqlStatement := `
    UPDATE books 
    SET title=$1, category_id=$2, description=$3, image_url=$4, release_year=$5, price=$6, total_page=$7, thickness=$8, modified_at=$9, modified_by=$10
    WHERE id=$11`
    
    _, err := database.DbConnection.Exec(sqlStatement, 
        input.Title, input.CategoryID, input.Description, input.ImageURL, 
        input.ReleaseYear, input.Price, input.TotalPage, input.Thickness, 
        time.Now(), "admin", id,
    )
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "book updated"})
}

func DeleteBook(c *gin.Context) {
    id := c.Param("id")
    
    var temp int
    errCheck := database.DbConnection.QueryRow("SELECT id FROM books WHERE id = $1", id).Scan(&temp)
    if errCheck != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "book not found"})
        return
    }

    sqlStatement := `DELETE FROM books WHERE id = $1`
    _, err := database.DbConnection.Exec(sqlStatement, id)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": "book deleted"})
}