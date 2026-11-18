package models

import "gorm.io/gorm"

type StudentGroup struct {
	gorm.Model

	StudentID uint    `gorm:"not null;uniqueIndex:idx_student_group" json:"student_id"`
	GroupID   uint    `gorm:"not null;uniqueIndex:idx_student_group" json:"group_id"`
	BookFee   float64 `gorm:"not null;default:0" json:"book_fee"`
}
