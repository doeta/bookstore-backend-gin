package database

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // Driver postgres
)

var DbConnection *sql.DB

func ConnectDB() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Info: .env file not found, using system environment variables")
	}

	// Ambil DATABASE_URL dari environment variable
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		panic("DATABASE_URL environment variable is not set!")
	}

	DbConnection, err = sql.Open("postgres", dbURL)
	if err != nil {
		panic(err)
	}

	err = DbConnection.Ping()
	if err != nil {
		panic(err)
	}
	fmt.Println("Sukses connect ke Database!")
}