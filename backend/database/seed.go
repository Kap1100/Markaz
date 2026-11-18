package database

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"markaz/models"

	"golang.org/x/crypto/bcrypt"
)

func CreateDirector() error {
	var count int64

	if err := DB.Model(&models.User{}).
		Where("role = ?", "Director").
		Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return nil
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Пароли Director-ро ворид кунед: ")
	password, err := reader.ReadString('\n')
	if err != nil {
		return err
	}

	password = strings.TrimSpace(password)

	if len(password) < 12 {
		return fmt.Errorf("парол бояд камаш 12 аломат дошта бошад")
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return err
	}

	director := models.User{
		Username:     "admin",
		PasswordHash: string(hash),
		FullName:     "Мудири марказ",
		Role:         "Director",
	}

	if err := DB.Create(&director).Error; err != nil {
		return err
	}

	permission := models.UserPermission{
		UserID:          director.ID,
		CanViewGroups:   true,
		CanViewStudents: true,
		CanViewTeachers: true,
		CanViewPayments: true,
		CanViewDebtors:  true,
		CanViewSettings: true,
	}

	return DB.Create(&permission).Error
}
