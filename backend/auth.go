package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"markaz/database"
	"markaz/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserSession struct {
	UserID    uint
	Role      string
	ExpiresAt time.Time
}

var sessions = struct {
	sync.Mutex
	Data map[string]UserSession
}{
	Data: make(map[string]UserSession),
}

func Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	var input LoginInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Маълумоти нодуруст", http.StatusBadRequest)
		return
	}

	var user models.User

	err := database.DB.Where("username = ?", input.Username).
		First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Номи корбар ё парол нодуруст аст", http.StatusUnauthorized)
		return
	}

	if err != nil {
		http.Error(w, "Хатои сервер", http.StatusInternalServerError)
		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(input.Password),
	)

	if err != nil {
		http.Error(w, "Номи корбар ё парол нодуруст аст", http.StatusUnauthorized)
		return
	}

	token := make([]byte, 32)

	if _, err := rand.Read(token); err != nil {
		http.Error(w, "Хатои сервер", http.StatusInternalServerError)
		return
	}

	sessionID := hex.EncodeToString(token)
	expires := time.Now().Add(8 * time.Hour)

	sessions.Lock()
	sessions.Data[sessionID] = UserSession{
		UserID:    user.ID,
		Role:      user.Role,
		ExpiresAt: expires,
	}
	sessions.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "markaz_session",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
		Expires:  expires,
		MaxAge:   28800,
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	json.NewEncoder(w).Encode(map[string]string{
		"message":   "Воридшавӣ муваффақ шуд!",
		"username":  user.Username,
		"full_name": user.FullName,
		"role":      user.Role,
	})
}
func Logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

	cookie, err := r.Cookie("markaz_session")
	if err == nil {
		sessions.Lock()
		delete(sessions.Data, cookie.Value)
		sessions.Unlock()
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "markaz_session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Шумо аз система баромадед",
	})
}
func GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
		return
	}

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

	var user models.User

	if err := database.DB.First(&user, session.UserID).Error; err != nil {
		http.Error(w, "Истифодабаранда ёфт нашуд", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	json.NewEncoder(w).Encode(map[string]string{
		"username":  user.Username,
		"full_name": user.FullName,
		"role":      user.Role,
	})
}
