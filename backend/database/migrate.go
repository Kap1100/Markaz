package database

import (
	"markaz/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&Student{},
		&Teacher{},
		&Course{},
		&Payment{},
		&models.User{},
		&models.UserPermission{},
		&models.Group{},
		&models.Student{},
		&models.StudentGroup{},
		&models.Payment{},
		&models.StudentBalance{},
		&models.CenterSetting{},
		&models.StudentBook{},
		&models.StudentBookPayment{},
	)
}
