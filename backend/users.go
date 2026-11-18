package main

import (
	"encoding/json"
	"net/http"

	"markaz/database"
	"markaz/models"

	"golang.org/x/crypto/bcrypt"
)

type NewUserInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`

	Groups   bool `json:"groups"`
	Students bool `json:"students"`
	Teachers bool `json:"teachers"`
	Payments bool `json:"payments"`
	Debtors  bool `json:"debtors"`
	Settings bool `json:"settings"`
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	var input NewUserInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Маълумоти нодуруст", http.StatusBadRequest)
		return
	}

	if input.Username == "" || input.Password == "" || input.FullName == "" {
		http.Error(w, "Ҳамаи маълумотро пур кунед", http.StatusBadRequest)
		return
	}

	if len(input.Password) < 12 {
		http.Error(w, "Парол бояд камаш 12 аломат дошта бошад", http.StatusBadRequest)
		return
	}

	if input.Role != "User" {
		http.Error(w, "Нақши истифодабаранда нодуруст аст", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		http.Error(w, "Хатои сервер", http.StatusInternalServerError)
		return
	}

	user := models.User{
		Username:     input.Username,
		PasswordHash: string(hash),
		FullName:     input.FullName,
		Role:         "User",
	}

	if err := database.DB.Create(&user).Error; err != nil {
		http.Error(w, "Ин номи корбар аллакай истифода мешавад", http.StatusConflict)
		return
	}

	permission := models.UserPermission{
		UserID:          user.ID,
		CanViewGroups:   input.Groups,
		CanViewStudents: input.Students,
		CanViewTeachers: input.Teachers,
		CanViewPayments: input.Payments,
		CanViewDebtors:  input.Debtors,
		CanViewSettings: input.Settings,
	}

	if err := database.DB.Create(&permission).Error; err != nil {
		database.DB.Delete(&user)
		http.Error(w, "Хатои сабти иҷозатҳо", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Истифодабаранда сохта шуд!",
	})
}

func ListUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	var users []models.User

	result := database.DB.Find(&users)

	if result.Error != nil {
		http.Error(w, "Хатои гирифтани истифодабарандагон",
			http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(users)
}

type UpdateUserInput struct {
	FullName string `json:"full_name"`

	Groups   bool `json:"groups"`
	Students bool `json:"students"`
	Teachers bool `json:"teachers"`
	Payments bool `json:"payments"`
	Debtors  bool `json:"debtors"`
	Settings bool `json:"settings"`
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	var input UpdateUserInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Маълумоти нодуруст", http.StatusBadRequest)
		return
	}

	id := r.URL.Query().Get("id")

	if id == "" || input.FullName == "" {
		http.Error(w, "ID ва ному насаб зарур аст", http.StatusBadRequest)
		return
	}

	var user models.User

	if err := database.DB.First(&user, id).Error; err != nil {
		http.Error(w, "Истифодабаранда ёфт нашуд", http.StatusNotFound)
		return
	}

	if err := database.DB.Model(&user).
		Update("full_name", input.FullName).Error; err != nil {
		http.Error(w, "Хатои навсозии маълумот", http.StatusInternalServerError)
		return
	}

	permission := models.UserPermission{}

	if err := database.DB.Where("user_id = ?", user.ID).
		First(&permission).Error; err != nil {
		http.Error(w, "Иҷозатҳо ёфт нашуданд", http.StatusNotFound)
		return
	}

	permission.CanViewGroups = input.Groups
	permission.CanViewStudents = input.Students
	permission.CanViewTeachers = input.Teachers
	permission.CanViewPayments = input.Payments
	permission.CanViewDebtors = input.Debtors
	permission.CanViewSettings = input.Settings

	if err := database.DB.Save(&permission).Error; err != nil {
		http.Error(w, "Хатои навсозии иҷозатҳо", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Маълумот нав карда шуд!",
	})
}
func GetUserPermissions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")

	if id == "" {
		http.Error(w, "ID нишон дода нашудааст", http.StatusBadRequest)
		return
	}

	var permission models.UserPermission

	if err := database.DB.Where("user_id = ?", id).
		First(&permission).Error; err != nil {
		http.Error(w, "Иҷозатҳо ёфт нашуданд", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(permission)
}
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "ID нишон дода нашудааст", http.StatusBadRequest)
		return
	}

	var user models.User

	if err := database.DB.First(&user, id).Error; err != nil {
		http.Error(w, "Истифодабаранда ёфт нашуд", http.StatusNotFound)
		return
	}

	if user.Role == "Director" {
		http.Error(w, "Ҳисоби Директорро нест кардан мумкин нест", http.StatusForbidden)
		return
	}

	if err := database.DB.Delete(&user).Error; err != nil {
		http.Error(w, "Хатои нест кардани истифодабаранда", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Истифодабаранда нест карда шуд!",
	})
}
