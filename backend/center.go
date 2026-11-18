package main

import (
	"encoding/json"
	"net/http"

	"markaz/database"
	"markaz/models"

	"gorm.io/gorm"
)

// Гирифтани маълумоти марказ
func GetCenterSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	var settings models.CenterSetting

	err := database.DB.First(&settings).Error

	if err == gorm.ErrRecordNotFound {
		settings = models.CenterSetting{
			Name:    "Маркази омӯзишии «Дониш»",
			Address: "Ҷамоати деҳоти Оббурдон, назди бинои Ҷамоат",
		}

		if err := database.DB.Create(&settings).Error; err != nil {
			http.Error(w, "Хатои сабти маълумот", http.StatusInternalServerError)
			return
		}
	} else if err != nil {
		http.Error(w, "Хатои гирифтани маълумот", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(settings)
}

// Сабт ё нав кардани маълумоти марказ
func SaveCenterSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	var input struct {
		Name    string `json:"name"`
		Address string `json:"address"`
		Phone   string `json:"phone"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Маълумоти фиристодашуда нодуруст аст", http.StatusBadRequest)
		return
	}

	if input.Name == "" {
		http.Error(w, "Номи марказро ворид кунед", http.StatusBadRequest)
		return
	}

	var settings models.CenterSetting

	err := database.DB.First(&settings).Error

	if err == gorm.ErrRecordNotFound {
		settings = models.CenterSetting{
			Name:    input.Name,
			Address: input.Address,
			Phone:   input.Phone,
		}

		err = database.DB.Create(&settings).Error
	} else if err == nil {
		err = database.DB.Model(&settings).Updates(map[string]interface{}{
			"name":    input.Name,
			"address": input.Address,
			"phone":   input.Phone,
		}).Error
	}

	if err != nil {
		http.Error(w, "Хатои сабти маълумот", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Маълумоти марказ сабт шуд",
		"data":    settings,
	})
}
