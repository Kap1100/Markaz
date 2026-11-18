package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"markaz/database"
	"markaz/models"
)

func CreateGroup(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "Танҳо POST иҷозат дода шудааст",
			http.StatusMethodNotAllowed)
		return
	}

	var group models.Group

	if err := json.NewDecoder(r.Body).Decode(&group); err != nil {
		http.Error(w, "Маълумоти нодуруст",
			http.StatusBadRequest)
		return
	}

	group.Course = strings.TrimSpace(group.Course)

	if group.Course == "" {
		http.Error(w, "Курсро интихоб кунед",
			http.StatusBadRequest)
		return
	}

	// Муайян кардани рақами гурӯҳи навбатӣ
	var count int64

	if err := database.DB.Model(&models.Group{}).
		Where("course = ?", group.Course).
		Count(&count).Error; err != nil {
		http.Error(w, "Хатои муайян кардани рақами гурӯҳ",
			http.StatusInternalServerError)
		return
	}

	group.Name = fmt.Sprintf("%s %d", group.Course, count+1)

	if err := database.DB.Create(&group).Error; err != nil {
		http.Error(w, "Хатои сабти гурӯҳ",
			http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(group)
}

func ListGroups(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Танҳо GET иҷозат дода шудааст",
			http.StatusMethodNotAllowed)
		return
	}

	var groups []models.Group

	if err := database.DB.Find(&groups).Error; err != nil {
		http.Error(w, "Хатои гирифтани гурӯҳҳо",
			http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(groups)
}

func GetGroupStudents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Танҳо GET иҷозат дода шудааст",
			http.StatusMethodNotAllowed)
		return
	}

	groupID := r.URL.Query().Get("id")

	if groupID == "" {
		http.Error(w, "ID-и гурӯҳ лозим аст",
			http.StatusBadRequest)
		return
	}

	var students []models.Student

	err := database.DB.
		Joins("JOIN student_groups ON student_groups.student_id = students.id").
		Where("student_groups.group_id = ?", groupID).
		Find(&students).Error

	if err != nil {
		http.Error(w, "Хатои гирифтани хонандагон",
			http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(students)
}
