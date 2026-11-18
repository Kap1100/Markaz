package main

import (
	"log"
	"net/http"
	"time"

	"markaz/database"
	"markaz/models"
)

func hasPermission(userID uint, permission string) bool {
	log.Println("Ҷадвал:", database.DB.Migrator().CurrentDatabase())
	log.Println("Ҷадвали UserPermission:",
		database.DB.Migrator().HasTable(&models.UserPermission{}))
	var p models.UserPermission

	err := database.DB.
		Where("user_id = ?", userID).
		First(&p).Error

	if err != nil {
		return false
	}

	switch permission {
	case "groups":
		return p.CanViewGroups
	case "students":
		return p.CanViewStudents
	case "teachers":
		return p.CanViewTeachers
	case "payments":
		return p.CanViewPayments
	case "debtors":
		return p.CanViewDebtors
	case "settings":
		return p.CanViewSettings
	default:
		return false
	}
}

func requirePermission(permission string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("markaz_session")
		if err != nil {
			http.Error(w, "Иҷозат нест", http.StatusUnauthorized)
			return
		}

		sessions.Lock()
		session, exists := sessions.Data[cookie.Value]
		sessions.Unlock()

		if !exists || time.Now().After(session.ExpiresAt) {
			http.Error(w, "Сессия ба охир расид", http.StatusUnauthorized)
			return
		}

		if session.Role == "Director" || session.Role == "Admin" {
			next(w, r)
			return
		}

		if !hasPermission(session.UserID, permission) {
			http.Error(w, "Шумо ба ин қисм иҷозат надоред", http.StatusForbidden)
			return
		}

		next(w, r)
	}
}

func requireManager(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("markaz_session")
		if err != nil {
			http.Error(w, "Иҷозат нест", http.StatusUnauthorized)
			return
		}

		sessions.Lock()
		session, exists := sessions.Data[cookie.Value]
		log.Println("Session exists:", exists)
		log.Println("Session role:", session.Role)
		sessions.Unlock()

		if !exists || time.Now().After(session.ExpiresAt) {
			http.Error(w, "Сессия ба охир расид", http.StatusUnauthorized)
			return
		}

		if session.Role != "Director" && session.Role != "Admin" {
			http.Error(w, "Танҳо мудир ва админ иҷозат доранд", http.StatusForbidden)
			return
		}
		log.Println("requireManager иҷозат дод:", r.URL.Path)
		log.Println("Нақши корбар:", session.Role)
		next(w, r)
	}
}
func requireDirector(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("markaz_session")
		if err != nil {
			http.Error(w, "Иҷозат нест", http.StatusUnauthorized)
			return
		}

		sessions.Lock()
		session, exists := sessions.Data[cookie.Value]
		sessions.Unlock()

		if !exists || time.Now().After(session.ExpiresAt) {
			http.Error(w, "Сессия ба охир расид", http.StatusUnauthorized)
			return
		}

		if session.Role != "Director" {
			http.Error(w, "Танҳо Директор иҷозат дорад", http.StatusForbidden)
			return
		}

		next(w, r)
	}
}
