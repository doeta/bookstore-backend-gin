# Quiz Golang Sanbercode

A REST API application for managing Books and Categories, built with **Golang (Gin)** and **PostgreSQL**.

## Features

- **CRUD Operations**: Manage Books and Categories.
- **Authentication**: Basic Auth implementation.
- **Database**: PostgreSQL with `sql-migrate` for migrations.

## Getting Started

### Prerequisites

- Go 1.25+
- PostgreSQL
- `sql-migrate` tool (`go install github.com/rubenv/sql-migrate/sql-migrate@latest`)

### Installation

1.  **Clone the repository**
2.  **Configure Environment**
    Copy `.env.example` to `.env` and adjust the database credentials:
    ```bash
    cp .env.example .env
    ```
3.  **Run Migrations**
    Create the necessary tables in your database:
    ```bash
    sql-migrate up
    ```
4.  **Run the Application**
    ```bash
    go run main.go
    ```
    The server will start at `http://localhost:8080`.

## API Documentation

All endpoints are prefixed with `/api` and require **Basic Authentication**.

- **Username**: `admin`
- **Password**: `password`

### Books

| Method | Endpoint     | Description         |
| :----- | :----------- | :------------------ |
| GET    | `/books`     | Get all books       |
| POST   | `/books`     | Create a new book   |
| GET    | `/books/:id` | Get a book by ID    |
| PUT    | `/books/:id` | Update a book by ID |
| DELETE | `/books/:id` | Delete a book by ID |

### Categories

| Method | Endpoint                | Description                        |
| :----- | :---------------------- | :--------------------------------- |
| GET    | `/categories`           | Get all categories                 |
| POST   | `/categories`           | Create a new category              |
| GET    | `/categories/:id`       | Get a category by ID               |
| PUT    | `/categories/:id`       | Update a category by ID            |
| DELETE | `/categories/:id`       | Delete a category by ID            |
| GET    | `/categories/:id/books` | Get all books in specific category |
