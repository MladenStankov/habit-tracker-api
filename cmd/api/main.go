package main

import (
	"fmt"
	"log"
	"os"

	"github.com/MladenStankov/habit-tracker-api/internal/db"
	"github.com/MladenStankov/habit-tracker-api/internal/handlers"
	"github.com/MladenStankov/habit-tracker-api/internal/middleware"
	"github.com/MladenStankov/habit-tracker-api/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
		os.Getenv("SSL_MODE"),
	)

	db.ConnectDB(dsn)
	db.DB.AutoMigrate(&models.User{}, &models.Habit{})

	r := gin.Default()

	auth := r.Group("/auth")
	{
		auth.POST("/login", handlers.Login)
		auth.POST("/register", handlers.Register)
	}

	habits := r.Group("/habits")
	habits.Use(middleware.JWTAuthMiddleware())
	{
		habits.POST("/", handlers.CreateHabit)
	}

	r.Run(":8080")
}
