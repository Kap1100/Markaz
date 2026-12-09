package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"errors"
	"markaz/database"
	"markaz/models"

	"gorm.io/gorm"

	"github.com/xuri/excelize/v2"
)

func DownloadExcelTemplate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Танҳо GET иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	f := excelize.NewFile()
	defer f.Close()

	sheet := "Хонандагон"
	f.SetSheetName("Sheet1", sheet)

	headers := []string{
		"Ному насаб",
		"Телефон",
		"Номи гурӯҳ",
		"Самти омӯзиш",
		"Пардохти моҳона",
		"Пули китоб",
		"Санаи дохилшавӣ",
	}

	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, header)
	}

	w.Header().Set(
		"Content-Type",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	)
	w.Header().Set(
		"Content-Disposition",
		`attachment; filename="markaz_students_template.xlsx"`,
	)

	if err := f.Write(w); err != nil {
		http.Error(w, fmt.Sprintf("Хатои сохтани Excel: %v", err), http.StatusInternalServerError)
		return
	}
	f.SetCellValue(sheet, "A2", "Санҷишов А")
	f.SetCellValue(sheet, "C2", "Англисӣ 1")
	f.SetCellValue(sheet, "D2", "Англисӣ")
	f.SetCellValue(sheet, "E2", 300)
	f.SetCellValue(sheet, "F2", 50)
	f.SetCellValue(sheet, "G2", "20.11.2026")
}

type ExcelStudent struct {
	FullName          string    `json:"full_name"`
	Phone             string    `json:"phone"`
	GroupName         string    `json:"group_name"`
	Course            string    `json:"course"`
	MonthlyPrice      float64   `json:"monthly_price"`
	BookFee           float64   `json:"book_fee"`
	JoinedAt          time.Time `json:"joined_at"`
	Row               int       `json:"row"`
	PossibleDuplicate bool      `json:"possible_duplicate"`
	Warning           string    `json:"warning"`
}

type ExcelPreview struct {
	Students []ExcelStudent `json:"students"`
	Errors   []string       `json:"errors"`
}

func PreviewStudentsExcel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Файли Excel қабул нашуд", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Файл интихоб нашудааст", http.StatusBadRequest)
		return
	}
	defer file.Close()

	f, err := excelize.OpenReader(file)
	if err != nil {
		http.Error(w, "Файли Excel хонда нашуд", http.StatusBadRequest)
		return
	}
	defer f.Close()

	rows, err := f.GetRows("Хонандагон")
	if err != nil {
		http.Error(w, "Варақи Хонандагон ёфт нашуд", http.StatusBadRequest)
		return
	}

	result := ExcelPreview{
		Students: []ExcelStudent{},
		Errors:   []string{},
	}

	// Барои ёфтани хонандагони такрорӣ дар худи Excel
	seen := make(map[string]int)

	for i, row := range rows {
		if i == 0 {
			continue
		}

		for len(row) < 7 {
			row = append(row, "")
		}

		student := ExcelStudent{
			FullName:  strings.TrimSpace(row[0]),
			Phone:     strings.TrimSpace(row[1]),
			GroupName: strings.TrimSpace(row[2]),
			Course:    strings.TrimSpace(row[3]),
			JoinedAt:  time.Time{},
			Row:       i + 1,
		}

		if student.FullName == "" ||
			student.GroupName == "" ||
			student.Course == "" {
			result.Errors = append(result.Errors,
				fmt.Sprintf("Сатри %d: маълумоти ҳатмӣ холӣ аст", i+1))
			continue
		}

		student.MonthlyPrice, err = strconv.ParseFloat(
			strings.TrimSpace(row[4]), 64,
		)

		if err != nil || student.MonthlyPrice < 0 {
			result.Errors = append(result.Errors,
				fmt.Sprintf("Сатри %d: нархи моҳона нодуруст аст", i+1))
			continue
		}

		student.BookFee = 0
		bookFeeText := strings.TrimSpace(row[5])

		if bookFeeText != "" {
			student.BookFee, err = strconv.ParseFloat(bookFeeText, 64)

			if err != nil || student.BookFee < 0 {
				result.Errors = append(result.Errors,
					fmt.Sprintf("Сатри %d: пули китоб нодуруст аст", i+1))
				continue
			}
		}
		// Хондани санаи дохилшавӣ аз сутуни G

		// Хондани санаи дохилшавӣ аз сутуни G
		joinedAtText := strings.TrimSpace(row[6])

		if joinedAtText == "" {
			result.Errors = append(result.Errors,
				fmt.Sprintf("Сатри %d: санаи дохилшавӣ нишон дода нашудааст", i+1))
			continue
		}

		dateLayouts := []string{
			"02.01.2006",
			"2006-01-02",
			"02/01/2006",
		}

		dateParsed := false

		for _, layout := range dateLayouts {
			student.JoinedAt, err = time.Parse(layout, joinedAtText)
			if err == nil {
				dateParsed = true
				break
			}
		}

		if !dateParsed {
			result.Errors = append(result.Errors,
				fmt.Sprintf("Сатри %d: сана бояд дар шакли 20.11.2026 ё 2026-11-20 бошад", i+1))
			continue
		}

		// Санҷиши такрорӣ дар худи Excel
		key := strings.ToLower(strings.TrimSpace(student.FullName)) +
			"|" + strings.TrimSpace(student.Phone)

		if previousIndex, exists := seen[key]; exists {
			student.PossibleDuplicate = true
			student.Warning = "Эҳтимол такрорӣ: дар Excel низ мавҷуд аст"

			result.Students[previousIndex].PossibleDuplicate = true
			result.Students[previousIndex].Warning =
				"Эҳтимол такрорӣ: ному насаб ва телефон якхелаанд"
		} else {
			seen[key] = len(result.Students)
		}
		// Санҷиш дар базаи маълумот
		var count int64
		query := database.DB.Model(&models.Student{}).
			Where("LOWER(TRIM(full_name)) = ?",
				strings.ToLower(student.FullName))

		if student.Phone != "" {
			query = query.Where("phone = ?", student.Phone)
		} else {
			query = query.Where("(phone = '' OR phone IS NULL)")
		}

		if err := query.Count(&count).Error; err != nil {
			http.Error(w, "Хатои санҷиши база: "+err.Error(),
				http.StatusInternalServerError)
			return
		}

		if count > 0 {
			student.PossibleDuplicate = true

			if student.Warning == "" {
				student.Warning = "Эҳтимол ин хонанда дар база мавҷуд аст"
			}
		}

		result.Students = append(result.Students, student)
	}

	json.NewEncoder(w).Encode(result)
}

func ImportStudentsExcel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	if r.Method != http.MethodPost {
		http.Error(w, "Танҳо POST иҷозат дода шудааст", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Файли Excel қабул нашуд", http.StatusBadRequest)
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Файли Excel интихоб нашудааст", http.StatusBadRequest)
		return
	}
	defer file.Close()

	f, err := excelize.OpenReader(file)
	if err != nil {
		http.Error(w, "Файли Excel хонда нашуд", http.StatusBadRequest)
		return
	}
	defer f.Close()

	rows, err := f.GetRows("Хонандагон")
	if err != nil {
		http.Error(w, "Варақи Хонандагон ёфт нашуд", http.StatusBadRequest)
		return
	}

	type ImportResult struct {
		Imported int      `json:"imported"`
		Skipped  int      `json:"skipped"`
		Groups   int      `json:"groups_created"`
		Messages []string `json:"messages"`
	}

	result := ImportResult{
		Messages: []string{},
	}

	tx := database.DB.Begin()
	if tx.Error != nil {
		http.Error(w, "Хатои оғози Transaction", http.StatusInternalServerError)
		return
	}

	rollback := func(message string, status int) {
		tx.Rollback()
		http.Error(w, message, status)
	}

	// Гурӯҳҳои дар ҳамин импорт сохташударо ҳисоб мекунем.
	createdGroups := make(map[string]bool)

	for i, row := range rows {
		if i == 0 {
			continue
		}

		for len(row) < 7 {
			row = append(row, "")
		}

		fullName := strings.TrimSpace(row[0])
		phone := strings.TrimSpace(row[1])
		groupName := strings.TrimSpace(row[2])
		course := strings.TrimSpace(row[3])

		if fullName == "" || groupName == "" || course == "" {
			rollback(fmt.Sprintf("Сатри %d: ному насаб, гурӯҳ ё самт холӣ аст", i+1), http.StatusBadRequest)
			return
		}

		monthlyPrice, err := strconv.ParseFloat(strings.TrimSpace(row[4]), 64)
		if err != nil || monthlyPrice < 0 {
			rollback(fmt.Sprintf("Сатри %d: нархи моҳона нодуруст аст", i+1), http.StatusBadRequest)
			return
		}

		bookFee := float64(0)
		bookText := strings.TrimSpace(row[5])

		if bookText != "" {
			bookFee, err = strconv.ParseFloat(bookText, 64)
			if err != nil || bookFee < 0 {
				rollback(fmt.Sprintf("Сатри %d: пули китоб нодуруст аст", i+1), http.StatusBadRequest)
				return
			}
		}
		joinedAtText := strings.TrimSpace(row[6])

		joinedAt, err := time.Parse("02.01.2006", joinedAtText)
		if err != nil {
			joinedAt, err = time.Parse("2006-01-02", joinedAtText)
		}

		if err != nil {
			rollback(
				fmt.Sprintf("Сатри %d: санаи дохилшавӣ нодуруст аст", i+1),
				http.StatusBadRequest,
			)
			return
		}

		// Санҷидани хонандаи такрорӣ.
		var existingStudent models.Student

		duplicateQuery := tx.Where("full_name = ?", fullName)

		if phone != "" {
			duplicateQuery = duplicateQuery.Where("phone = ?", phone)
		} else {
			duplicateQuery = duplicateQuery.Where(
				"(phone = '' OR phone IS NULL)",
			)
		}

		err = duplicateQuery.First(&existingStudent).Error

		if err == nil {
			result.Skipped++
			result.Messages = append(result.Messages,
				fmt.Sprintf("Сатри %d: хонандаи такрорӣ — %s", i+1, fullName))
			continue
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			rollback("Хатои санҷидани хонанда: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Ёфтани гурӯҳи мавҷуда.
		var group models.Group

		err = tx.Where(
			"name = ? AND course = ?",
			groupName,
			course,
		).First(&group).Error

		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Агар гурӯҳ набошад, месозем.
			group = models.Group{
				Name:         groupName,
				Course:       course,
				MonthlyPrice: monthlyPrice,
			}

			if err := tx.Create(&group).Error; err != nil {
				rollback("Хатои сохтани гурӯҳ: "+err.Error(), http.StatusInternalServerError)
				return
			}

			groupKey := strings.ToLower(groupName + "|" + course)
			if !createdGroups[groupKey] {
				createdGroups[groupKey] = true
				result.Groups++
			}

		} else if err != nil {
			rollback("Хатои ҷустуҷӯи гурӯҳ: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Сабти хонанда.
		student := models.Student{
			FullName: fullName,
			Phone:    phone,
			BookFee:  bookFee,
		}

		if err := tx.Create(&student).Error; err != nil {
			rollback("Хатои сабти хонанда: "+err.Error(), http.StatusInternalServerError)
			return
		}

		// Пайваст кардани хонанда ба гурӯҳ.
		membership := models.StudentGroup{
			StudentID: student.ID,
			GroupID:   group.ID,
			BookFee:   bookFee,
			JoinedAt:  joinedAt,
		}

		if err := tx.Create(&membership).Error; err != nil {
			rollback("Хатои пайваст кардани хонанда ба гурӯҳ: "+err.Error(), http.StatusInternalServerError)
			return
		}

		result.Imported++

		log.Printf(
			"IMPORT DEBUG: student_id=%d, group_id=%d, student=%s, group=%s",
			student.ID,
			group.ID,
			student.FullName,
			group.Name,
		)
	}

	if err := tx.Commit().Error; err != nil {
		http.Error(w, "Хатои сабти маълумот: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(result)
}
