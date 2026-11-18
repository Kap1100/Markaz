package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"markaz/database"
	"markaz/models"
)

// Илова кардани хонанда
func CreateStudent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "Танҳо POST иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	var student models.Student

	if err := json.NewDecoder(r.Body).Decode(&student); err != nil {
		http.Error(w, "Маълумот нодуруст аст", http.StatusBadRequest)
		return
	}

	if student.FullName == "" {
		http.Error(w, "Ному насабро ворид кунед", http.StatusBadRequest)
		return
	}

	if err := database.DB.Create(&student).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(student)
}

// Гирифтани рӯйхати хонандагон бо гурӯҳҳояшон
func GetStudents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Танҳо GET иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	var students []models.Student

	if err := database.DB.Find(&students).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type StudentResponse struct {
		models.Student
		Groups []models.Group `json:"groups"`
	}

	var result []StudentResponse

	for _, student := range students {
		var links []models.StudentGroup

		if err := database.DB.Where("student_id = ?", student.ID).
			Find(&links).Error; err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var groups []models.Group

		for _, link := range links {
			var group models.Group

			if err := database.DB.First(&group, link.GroupID).Error; err == nil {
				groups = append(groups, group)
			}
		}

		result = append(result, StudentResponse{
			Student: student,
			Groups:  groups,
		})
	}

	if result == nil {
		result = []StudentResponse{}
	}

	json.NewEncoder(w).Encode(result)
}
func GetStudentDetails(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Танҳо GET иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	// Гирифтани ID аз URL
	id, err := strconv.ParseUint(r.URL.Query().Get("student_id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "ID-и хонанда нодуруст аст", http.StatusBadRequest)
		return
	}

	// Гирифтани хонанда
	var student models.Student
	if err := database.DB.First(&student, uint(id)).Error; err != nil {
		http.Error(w, "Хонанда ёфт нашуд", http.StatusNotFound)
		return
	}

	now := time.Now()
	month := int(now.Month())
	year := now.Year()

	// Гирифтани гурӯҳҳои хонанда
	var memberships []models.StudentGroup
	if err := database.DB.Where("student_id = ?", student.ID).Find(&memberships).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	type GroupDetails struct {
		GroupID            uint    `json:"group_id"`
		GroupName          string  `json:"group_name"`
		MonthlyPrice       float64 `json:"monthly_price"`
		BookFee            float64 `json:"book_fee"`
		MonthlyTotal       float64 `json:"monthly_total"`
		PaidThisMonth      float64 `json:"paid_this_month"`
		RemainingThisMonth float64 `json:"remaining_this_month"`
	}

	var groups []GroupDetails

	for _, membership := range memberships {
		var group models.Group
		if err := database.DB.First(&group, membership.GroupID).Error; err != nil {
			continue
		}

		total := group.MonthlyPrice + membership.BookFee

		var paid float64
		database.DB.Model(&models.Payment{}).
			Where("student_id = ? AND group_id = ? AND month = ? AND year = ?",
				student.ID, group.ID, month, year).
			Select("COALESCE(SUM(amount), 0)").
			Scan(&paid)

		remaining := total - paid
		if remaining < 0 {
			remaining = 0
		}

		groups = append(groups, GroupDetails{
			GroupID:            group.ID,
			GroupName:          group.Name,
			MonthlyPrice:       group.MonthlyPrice,
			BookFee:            membership.BookFee,
			MonthlyTotal:       total,
			PaidThisMonth:      paid,
			RemainingThisMonth: remaining,
		})
	}

	// Гирифтани бақияи маблағи хонанда
	var balance models.StudentBalance
	balanceErr := database.DB.Where("student_id = ?", student.ID).First(&balance).Error
	if balanceErr != nil {
		balance.Amount = 0
	}

	// Гирифтани таърихи пардохтҳо
	var payments []models.Payment
	if err := database.DB.Where("student_id = ?", student.ID).
		Order("paid_at DESC").
		Find(&payments).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Ҳисоб кардани маблағи умумии пардохтҳои сабтшуда
	var totalPaid float64
	for _, payment := range payments {
		totalPaid += payment.Amount
	}

	if groups == nil {
		groups = []GroupDetails{}
	}
	if payments == nil {
		payments = []models.Payment{}
	}

	response := map[string]interface{}{
		"student":    student,
		"groups":     groups,
		"balance":    balance.Amount,
		"total_paid": totalPaid,
		"payments":   payments,
		"month":      month,
		"year":       year,
	}

	json.NewEncoder(w).Encode(response)
}

// Ба гурӯҳ дохил кардани хонанда

func EnrollStudent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "Танҳо POST иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	var data struct {
		StudentID uint    `json:"student_id"`
		GroupID   uint    `json:"group_id"`
		BookFee   float64 `json:"book_fee"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Маълумот нодуруст аст", http.StatusBadRequest)
		return
	}

	if data.StudentID == 0 || data.GroupID == 0 {
		http.Error(w, "ID-и хонанда ва гурӯҳ лозим аст", http.StatusBadRequest)
		return
	}

	if data.BookFee < 0 {
		http.Error(w, "Пули китоб набояд манфӣ бошад", http.StatusBadRequest)
		return
	}

	var student models.Student
	if err := database.DB.First(&student, data.StudentID).Error; err != nil {
		http.Error(w, "Хонанда ёфт нашуд", http.StatusNotFound)
		return
	}

	var group models.Group
	if err := database.DB.First(&group, data.GroupID).Error; err != nil {
		http.Error(w, "Гурӯҳ ёфт нашуд", http.StatusNotFound)
		return
	}

	membership := models.StudentGroup{
		StudentID: data.StudentID,
		GroupID:   data.GroupID,
		BookFee:   data.BookFee,
	}

	err := database.DB.Where(
		"student_id = ? AND group_id = ?",
		data.StudentID,
		data.GroupID,
	).FirstOrCreate(&membership).Error

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Хонанда ба гурӯҳ дохил карда шуд",
	})
}

// Хориҷ кардани хонанда танҳо аз як гурӯҳ
func RemoveStudentFromGroup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "Танҳо POST иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	var data struct {
		StudentID uint `json:"student_id"`
		GroupID   uint `json:"group_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Маълумот нодуруст аст", http.StatusBadRequest)
		return
	}

	if data.StudentID == 0 || data.GroupID == 0 {
		http.Error(w, "ID-и хонанда ва гурӯҳ лозим аст", http.StatusBadRequest)
		return
	}

	result := database.DB.Unscoped().
		Where("student_id = ? AND group_id = ?", data.StudentID, data.GroupID).
		Delete(&models.StudentGroup{})

	if result.Error != nil {
		http.Error(w, result.Error.Error(), http.StatusInternalServerError)
		return
	}

	if result.RowsAffected == 0 {
		http.Error(w, "Хонанда дар ин гурӯҳ нест", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Хонанда аз ин гурӯҳ хориҷ карда шуд",
	})
}
