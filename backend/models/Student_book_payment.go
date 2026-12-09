package models

import (
	"time"

	"gorm.io/gorm"
)

type StudentBookPayment struct {
	gorm.Model
	StudentID     uint      `gorm:"not null;index" json:"student_id"`
	StudentBookID uint      `gorm:"not null;index" json:"student_book_id"`
	Amount        float64   `gorm:"not null" json:"amount"`
	PaidAt        time.Time `gorm:"not null" json:"paid_at"`
}
