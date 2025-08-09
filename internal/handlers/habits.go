package handlers

import (
	"net/http"

	"github.com/MladenStankov/habit-tracker-api/internal/db"
	"github.com/MladenStankov/habit-tracker-api/internal/models"
	"github.com/gin-gonic/gin"
)

type CreateHabitInput struct {
	Title     string `json:"title" binding:"required"`
	Frequency string `json:"frequency" binding:"required"`
}

func CreateHabit(c *gin.Context) {
	var input CreateHabitInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("userID")

	uid := userID.(uint)

	habit := models.Habit{
		Title:     input.Title,
		Frequency: input.Frequency,
		UserID:    uid,
	}

	result := db.DB.Create(&habit)

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error with creating habit"})
	}

	c.JSON(http.StatusCreated, gin.H{"habit": habit})
}
