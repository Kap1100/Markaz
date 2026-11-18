package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"markaz/database"
)

type PaymentHistoryItem struct {
	ID        uint      `json:"id"`
	FullName  string    `json:"full_name"`
	GroupName string    `json:"group_name"`
	Amount    float64   `json:"amount"`
	Month     int       `json:"month"`
	Year      int       `json:"year"`
	PaidAt    time.Time `json:"paid_at"`
}

// Рӯйхати пардохтҳо
func ListPayments(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Танҳо GET иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	var payments []PaymentHistoryItem

	query := database.DB.Table("payments AS p").
		Select(`
			p.id,
			students.full_name,
			groups.name AS group_name,
			p.amount,
			p.month,
			p.year,
			p.paid_at
		`).
		Joins("JOIN students ON students.id = p.student_id").
		Joins("JOIN groups ON groups.id = p.group_id")

	// Филтр аз рӯйи моҳ
	if r.URL.Query().Get("month") != "" {
		month, err := strconv.Atoi(r.URL.Query().Get("month"))
		if err != nil || month < 1 || month > 12 {
			http.Error(w, "Моҳ нодуруст аст", http.StatusBadRequest)
			return
		}
		query = query.Where("p.month = ?", month)
	}

	// Филтр аз рӯйи сол
	if r.URL.Query().Get("year") != "" {
		year, err := strconv.Atoi(r.URL.Query().Get("year"))
		if err != nil || year < 2020 {
			http.Error(w, "Сол нодуруст аст", http.StatusBadRequest)
			return
		}
		query = query.Where("p.year = ?", year)
	}

	err := query.Order("p.paid_at DESC").Scan(&payments).Error
	if err != nil {
		http.Error(w, "Хатои гирифтани пардохтҳо", http.StatusInternalServerError)
		return
	}

	if payments == nil {
		payments = []PaymentHistoryItem{}
	}

	json.NewEncoder(w).Encode(payments)
}

// Даромади моҳи ҷорӣ
func GetPaymentSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Танҳо GET иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()
	month := int(now.Month())
	year := now.Year()

	var income float64

	err := database.DB.Table("payments").
		Where("month = ? AND year = ?", month, year).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&income).Error

	if err != nil {
		http.Error(w, "Хатои ҳисоб кардани даромад", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"income": income,
		"month":  month,
		"year":   year,
	})
}
