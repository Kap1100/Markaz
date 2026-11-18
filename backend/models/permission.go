package models

import "gorm.io/gorm"

type UserPermission struct {
	gorm.Model

	UserID          uint `gorm:"uniqueIndex;not null"`
	CanViewGroups   bool `gorm:"default:false"`
	CanViewStudents bool `gorm:"default:false"`
	CanViewTeachers bool `gorm:"default:false"`
	CanViewPayments bool `gorm:"default:false"`
	CanViewDebtors  bool `gorm:"default:false"`
	CanViewSettings bool `gorm:"default:false"`
}
