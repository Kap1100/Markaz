package models

import "gorm.io/gorm"

type Student struct {
	gorm.Model
	FullName string  `gorm:"not null" json:"full_name"`
	Phone    string  `json:"phone"`
	BookFee  float64 `gorm:"default:0" json:"book_fee"`
}
