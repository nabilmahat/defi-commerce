package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"

    "github.com/nabilmahat/go-microservice/services/auth-service/internal/database"
)

func main() {

    // Load environment variables
    if err := godotenv.Load(); err != nil {
        panic("Error loading .env file")
    }

    // Connect PostgreSQL
    db := database.ConnectPostgres()
    defer db.Close()

    // Initialize Gin
    router := gin.Default()

    // Health check
    router.GET("/health", func(c *gin.Context) {

        c.JSON(http.StatusOK, gin.H{
            "status":   "healthy",
            "database": "connected",
        })

    })

    router.Run(":8080")
}