package models

import (
	"time"

	"gorm.io/gorm"
)

type Payment struct {
	gorm.Model

	StudentID   uint      `gorm:"not null;index" json:"student_id"`
	GroupID     uint      `gorm:"not null;index" json:"group_id"`
	Amount      float64   `gorm:"not null" json:"amount"`
	Month       int       `gorm:"not null" json:"month"`
	Year        int       `gorm:"not null" json:"year"`
	PaidAt      time.Time `gorm:"not null" json:"paid_at"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
}
type StudentBalance struct {
	gorm.Model

	StudentID uint    `gorm:"not null;uniqueIndex" json:"student_id"`
	Amount    float64 `gorm:"not null;default:0" json:"amount"`
}
