package models

import "gorm.io/gorm"

type Group struct {
	gorm.Model
	Name         string  `gorm:"not null" json:"name"`
	Course       string  `gorm:"not null" json:"course"`
	Teacher      string  `json:"teacher"`
	MonthlyPrice float64 `json:"monthly_price"`
}
