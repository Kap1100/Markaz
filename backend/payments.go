package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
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

	monthlyTotal := membership.MonthlyPrice + membership.BookFee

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
	mode := r.URL.Query().Get("mode")
	if mode == "" {
		mode = "month"
	}

	var cutoff time.Time

	if mode == "date" {
		dateText := r.URL.Query().Get("date")
		parsed, err := time.ParseInLocation("2006-01-02", dateText, time.Local)
		if err != nil {
			http.Error(w, "Сана нодуруст аст", http.StatusBadRequest)
			return
		}
		cutoff = parsed.AddDate(0, 0, 1)

	} else if mode == "month" {
		month := int(now.Month())
		year := now.Year()

		var err error

		if value := r.URL.Query().Get("month"); value != "" {
			month, err = strconv.Atoi(value)
			if err != nil || month < 1 || month > 12 {
				http.Error(w, "Моҳ нодуруст аст", http.StatusBadRequest)
				return
			}
		}

		if value := r.URL.Query().Get("year"); value != "" {
			year, err = strconv.Atoi(value)
			if err != nil || year < 2020 {
				http.Error(w, "Сол нодуруст аст", http.StatusBadRequest)
				return
			}
		}

		start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
		currentMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)

		if start.Before(currentMonth) {
			cutoff = start.AddDate(0, 1, 0)
		} else {
			cutoff = now.Add(time.Nanosecond)
		}
	} else {
		http.Error(w, "Намуди ҳисоб нодуруст аст", http.StatusBadRequest)
		return
	}

	// Санаи ояндаро ҳисоб намекунем.
	maxCutoff := now.Add(time.Nanosecond)
	if cutoff.After(maxCutoff) {
		cutoff = maxCutoff
	}

	type Membership struct {
		StudentID    uint
		FullName     string
		Phone        string
		GroupID      uint
		GroupName    string
		MonthlyPrice float64
		BookFee      float64
		JoinedAt     time.Time
	}

	var memberships []Membership

	err := database.DB.Table("student_groups AS sg").
		Select(`
			sg.student_id,
			students.full_name,
			students.phone,
			sg.group_id,
			groups.name AS group_name,
			sg.monthly_price,
			sg.book_fee,
			sg.joined_at
		`).
		Joins("JOIN students ON students.id = sg.student_id").
		Joins("JOIN groups ON groups.id = sg.group_id").
		Where("sg.joined_at < ?", cutoff).
		Scan(&memberships).Error

	if err != nil {
		http.Error(w, "Хатои гирифтани гурӯҳҳо", http.StatusInternalServerError)
		return
	}

	type PaymentKey struct {
		StudentID uint
		GroupID   uint
		Month     int
		Year      int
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
		Months    string  `json:"months"`
	}

	type Installment struct {
		DueDate   time.Time
		Total     float64
		Paid      float64
		Remaining float64
		Group     *Debtor
	}

	studentIDs := make([]uint, 0)
	seen := make(map[uint]bool)

	for _, m := range memberships {
		if !seen[m.StudentID] {
			seen[m.StudentID] = true
			studentIDs = append(studentIDs, m.StudentID)
		}
	}

	if len(studentIDs) == 0 {
		json.NewEncoder(w).Encode([]Debtor{})
		return
	}

	var payments []models.Payment

	if err := database.DB.
		Where("student_id IN ? AND paid_at < ?", studentIDs, cutoff).
		Find(&payments).Error; err != nil {
		http.Error(w, "Хатои гирифтани пардохтҳо", http.StatusInternalServerError)
		return
	}

	paymentMap := make(map[PaymentKey]float64)

	for _, p := range payments {
		key := PaymentKey{
			StudentID: p.StudentID,
			GroupID:   p.GroupID,
			Month:     p.Month,
			Year:      p.Year,
		}
		paymentMap[key] += p.Amount
	}

	var balances []models.StudentBalance

	if err := database.DB.
		Where("student_id IN ?", studentIDs).
		Find(&balances).Error; err != nil {
		http.Error(w, "Хатои гирифтани баланс", http.StatusInternalServerError)
		return
	}

	balanceMap := make(map[uint]float64)

	for _, b := range balances {
		balanceMap[b.StudentID] = b.Amount
	}

	monthNames := []string{
		"Январ", "Феврал", "Март", "Апрел",
		"Май", "Июн", "Июл", "Август",
		"Сентябр", "Октябр", "Ноябр", "Декабр",
	}

	var debtors []*Debtor
	installmentsByStudent := make(map[uint][]*Installment)

	for _, m := range memberships {
		monthlyTotal := m.MonthlyPrice + m.BookFee

		if monthlyTotal <= 0 || m.JoinedAt.IsZero() {
			continue
		}

		debtor := &Debtor{
			StudentID: m.StudentID,
			FullName:  m.FullName,
			Phone:     m.Phone,
			GroupID:   m.GroupID,
			GroupName: m.GroupName,
		}

		joined := m.JoinedAt.In(time.Local)

		cursor := time.Date(
			joined.Year(), joined.Month(), 1,
			0, 0, 0, 0, time.Local,
		)

		for !cursor.After(cutoff) {
			year := cursor.Year()
			month := int(cursor.Month())

			lastDay := time.Date(
				year, cursor.Month()+1, 0,
				0, 0, 0, 0, time.Local,
			).Day()

			dueDay := joined.Day()
			if dueDay > lastDay {
				dueDay = lastDay
			}

			dueDate := time.Date(
				year, cursor.Month(), dueDay,
				0, 0, 0, 0, time.Local,
			)

			// Пеш аз рӯзи пардохт қарз ҳисоб намешавад.
			if !dueDate.Before(cutoff) {
				break
			}

			// Моҳҳои пеш аз дохилшавӣ ҳисоб намешаванд.
			if !dueDate.Before(joined) {
				key := PaymentKey{
					StudentID: m.StudentID,
					GroupID:   m.GroupID,
					Month:     month,
					Year:      year,
				}

				paid := paymentMap[key]
				if paid > monthlyTotal {
					paid = monthlyTotal
				}

				remaining := monthlyTotal - paid

				debtor.Total += monthlyTotal
				debtor.Paid += paid
				debtor.Remaining += remaining

				if remaining > 0 {
					installment := &Installment{
						DueDate:   dueDate,
						Total:     monthlyTotal,
						Paid:      paid,
						Remaining: remaining,
						Group:     debtor,
					}

					installmentsByStudent[m.StudentID] =
						append(installmentsByStudent[m.StudentID], installment)
				}
			}

			cursor = cursor.AddDate(0, 1, 0)
		}

		if debtor.Remaining > 0 {
			debtors = append(debtors, debtor)
		}
	}

	// Баланс ба қарзҳои қадимтарин, дар ҳамаи гурӯҳҳо,
	// танҳо як маротиба тақсим карда мешавад.
	for studentID, installments := range installmentsByStudent {
		sort.Slice(installments, func(i, j int) bool {
			return installments[i].DueDate.Before(installments[j].DueDate)
		})

		balance := balanceMap[studentID]

		for _, item := range installments {
			if balance <= 0 {
				break
			}

			use := item.Remaining
			if use > balance {
				use = balance
			}

			item.Remaining -= use
			item.Paid += use

			item.Group.Paid += use
			item.Group.Remaining -= use

			balance -= use
		}
	}

	// Сохтани рӯйхати моҳҳои қарздор.
	result := make([]Debtor, 0)

	for _, debtor := range debtors {
		if debtor.Remaining <= 0 {
			continue
		}

		var months []string

		for _, item := range installmentsByStudent[debtor.StudentID] {
			if item.Group != debtor || item.Remaining <= 0 {
				continue
			}

			name := monthNames[int(item.DueDate.Month())-1]

			months = append(months, fmt.Sprintf(
				"%s %d: %.2f сомонӣ",
				name,
				item.DueDate.Year(),
				item.Remaining,
			))
		}

		debtor.Months = strings.Join(months, "; ")
		result = append(result, *debtor)
	}

	json.NewEncoder(w).Encode(result)
}
