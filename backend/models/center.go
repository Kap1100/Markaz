package models

import "gorm.io/gorm"

type CenterSetting struct {
	gorm.Model

	Name    string `gorm:"size:200;not null" json:"name"`
	Address string `gorm:"size:300" json:"address"`
	Phone   string `gorm:"size:30" json:"phone"`
	Logo    string `gorm:"size:500" json:"logo"`
}
