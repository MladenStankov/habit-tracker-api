package models

import "gorm.io/gorm"

type Habit struct {
	gorm.Model
	Title     string
	Frequency string // e.g., daily, weekly
	UserID    uint
}
