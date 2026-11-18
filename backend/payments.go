package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"markaz/database"
	"markaz/models"

	"gorm.io/gorm"
)

func CreatePayment(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "Танҳо POST иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	var data struct {
		StudentID uint    `json:"student_id"`
		GroupID   uint    `json:"group_id"`
		Amount    float64 `json:"amount"`
		Month     int     `json:"month"`
		Year      int     `json:"year"`
	}

	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		http.Error(w, "Маълумот нодуруст аст", http.StatusBadRequest)
		return
	}

	if data.StudentID == 0 || data.GroupID == 0 ||
		data.Amount <= 0 || data.Month < 1 || data.Month > 12 ||
		data.Year < 2020 {
		http.Error(w, "Маълумоти пардохт нодуруст аст", http.StatusBadRequest)
		return
	}

	var membership models.StudentGroup
	if err := database.DB.Where(
		"student_id = ? AND group_id = ?",
		data.StudentID, data.GroupID,
	).First(&membership).Error; err != nil {
		http.Error(w, "Хонанда дар ин гурӯҳ нест", http.StatusNotFound)
		return
	}

	var group models.Group
	if err := database.DB.First(&group, data.GroupID).Error; err != nil {
		http.Error(w, "Гурӯҳ ёфт нашуд", http.StatusNotFound)
		return
	}

	monthlyTotal := group.MonthlyPrice + membership.BookFee

	var result struct {
		Paid float64
	}

	err := database.DB.Model(&models.Payment{}).
		Where("student_id = ? AND group_id = ? AND month = ? AND year = ?",
			data.StudentID, data.GroupID, data.Month, data.Year).
		Select("COALESCE(SUM(amount), 0)").
		Scan(&result.Paid).Error

	if err != nil {
		http.Error(w, "Хатои ҳисоб кардани пардохтҳо", http.StatusInternalServerError)
		return
	}

	var balance models.StudentBalance
	err = database.DB.Where("student_id = ?", data.StudentID).
		First(&balance).Error

	if err != nil && err != gorm.ErrRecordNotFound {
		http.Error(w, "Хатои гирифтани баланси хонанда", http.StatusInternalServerError)
		return
	}

	// Ҳамаи амалҳо дар як транзаксия иҷро мешаванд.
	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err == gorm.ErrRecordNotFound {
			balance = models.StudentBalance{
				StudentID: data.StudentID,
				Amount:    0,
			}
			if err := tx.Create(&balance).Error; err != nil {
				return err
			}
		}

		// Аввал баланси пешина барои пардохти қарз истифода мешавад.
		remaining := monthlyTotal - result.Paid
		if remaining < 0 {
			remaining = 0
		}

		fromBalance := balance.Amount
		if fromBalance > remaining {
			fromBalance = remaining
		}

		if fromBalance > 0 {
			balance.Amount -= fromBalance
			if err := tx.Save(&balance).Error; err != nil {
				return err
			}

			payment := models.Payment{
				StudentID: data.StudentID,
				GroupID:   data.GroupID,
				Amount:    fromBalance,
				Month:     data.Month,
				Year:      data.Year,
				PaidAt:    time.Now(),
			}
			if err := tx.Create(&payment).Error; err != nil {
				return err
			}

			result.Paid += fromBalance
		}

		// Пардохти нав: қисми лозим ба қарз, боқимонда ба баланс.
		remaining = monthlyTotal - result.Paid
		if remaining < 0 {
			remaining = 0
		}

		toPayment := data.Amount
		if toPayment > remaining {
			toPayment = remaining
		}

		extra := data.Amount - toPayment

		if toPayment > 0 {
			payment := models.Payment{
				StudentID: data.StudentID,
				GroupID:   data.GroupID,
				Amount:    toPayment,
				Month:     data.Month,
				Year:      data.Year,
				PaidAt:    time.Now(),
			}
			if err := tx.Create(&payment).Error; err != nil {
				return err
			}
			result.Paid += toPayment
		}

		if extra > 0 {
			balance.Amount += extra
			if err := tx.Save(&balance).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		http.Error(w, "Хатои сабти пардохт", http.StatusInternalServerError)
		return
	}

	var finalBalance models.StudentBalance
	database.DB.Where("student_id = ?", data.StudentID).First(&finalBalance)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message":         "Пардохт бомуваффақият сабт шуд",
		"paid":            result.Paid,
		"total":           monthlyTotal,
		"remaining":       monthlyTotal - result.Paid,
		"student_balance": finalBalance.Amount,
	})
}

func GetDebtors(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodGet {
		http.Error(w, "Танҳо GET иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()

	month := int(now.Month())
	year := now.Year()

	var err error

	if r.URL.Query().Get("month") != "" {
		month, err = strconv.Atoi(r.URL.Query().Get("month"))
		if err != nil || month < 1 || month > 12 {
			http.Error(w, "Моҳ нодуруст аст", http.StatusBadRequest)
			return
		}
	}

	if r.URL.Query().Get("year") != "" {
		year, err = strconv.Atoi(r.URL.Query().Get("year"))
		if err != nil || year < 2020 {
			http.Error(w, "Сол нодуруст аст", http.StatusBadRequest)
			return
		}
	}

	type Debtor struct {
		StudentID uint    `json:"student_id"`
		FullName  string  `json:"full_name"`
		Phone     string  `json:"phone"`
		GroupID   uint    `json:"group_id"`
		GroupName string  `json:"group_name"`
		Total     float64 `json:"total"`
		Paid      float64 `json:"paid"`
		Remaining float64 `json:"remaining"`
	}

	var debtors []Debtor

	err = database.DB.Table("student_groups AS sg").
		Select(`
			students.id AS student_id,
			students.full_name,
			students.phone,
			groups.id AS group_id,
			groups.name AS group_name,
			(groups.monthly_price + sg.book_fee) AS total,
			COALESCE(p.paid, 0) AS paid,
			(groups.monthly_price + sg.book_fee - COALESCE(p.paid, 0)) AS remaining
		`).
		Joins("JOIN students ON students.id = sg.student_id").
		Joins("JOIN groups ON groups.id = sg.group_id").
		Joins(`
			LEFT JOIN (
				SELECT student_id, group_id, SUM(amount) AS paid
				FROM payments
				WHERE month = ? AND year = ?
				GROUP BY student_id, group_id
			) AS p ON p.student_id = sg.student_id AND p.group_id = sg.group_id
		`, month, year).
		Where("(groups.monthly_price + sg.book_fee) > COALESCE(p.paid, 0)").
		Scan(&debtors).Error

	if err != nil {
		http.Error(w, "Хатои гирифтани қарздорон: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(debtors)
}
