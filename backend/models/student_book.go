package models

import (
	"time"

	"gorm.io/gorm"
)

type StudentBook struct {
	gorm.Model

	StudentID uint      `gorm:"not null;index" json:"student_id"`
	BookName  string    `gorm:"not null" json:"book_name"`
	Level     string    `json:"level"`
	Price     float64   `gorm:"not null" json:"price"`
	Paid      float64   `gorm:"not null;default:0" json:"paid"`
	TakenAt   time.Time `gorm:"not null" json:"taken_at"`
}
