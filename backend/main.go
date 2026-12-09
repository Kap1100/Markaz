package main

import (
	"fmt"
	"log"
	"markaz/database"
	"markaz/handlers"
	"net/http"
	"os"
	"time"
)

func main() {
	database.Connect()

	db := database.DB

	err := database.Migrate(db)
	if err != nil {
		log.Fatal("Хатои сохтани ҷадвалҳо:", err)
	}
	if err := database.CreateDirector(); err != nil {
		log.Fatal("Хатои сохтани Director:", err)
	}
	fmt.Println("Ҷадвалҳо бомуваффақият сохта шуданд!")

	http.HandleFunc("/", loginPageHandler)
	http.HandleFunc("/dashboard", dashboardHandler)
	http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			loginPageHandler(w, r)
			return
		}

		if r.Method == http.MethodPost {
			Login(w, r)
			return
		}

		http.Error(w, "Методи нодуруст", http.StatusMethodNotAllowed)
	})
	http.HandleFunc("/users/create", requireManager(CreateUser))
	http.HandleFunc("/users/list", requireManager(ListUsers))
	http.HandleFunc("/users/update", requireManager(UpdateUser))
	http.HandleFunc("/users/permissions", requireManager(GetUserPermissions))
	http.HandleFunc("/users/delete", requireDirector(DeleteUser))
	http.HandleFunc("/auth/me", GetCurrentUser)
	http.HandleFunc("/groups/create", requireManager(CreateGroup))
	http.HandleFunc("/groups/list", requirePermission("groups", ListGroups))
	http.HandleFunc("/groups/students", requirePermission("groups", GetGroupStudents))
	http.HandleFunc("/students/create", requirePermission("students", CreateStudent))
	http.HandleFunc("/students/list", requirePermission("students", GetStudents))
	http.HandleFunc("/students/details", requirePermission("students", GetStudentDetails))
	http.HandleFunc("/students/enroll", requirePermission("students", EnrollStudent))
	http.HandleFunc("/students/books/add", requirePermission("students", AddStudentBook))
	http.HandleFunc("/students/books/list", requirePermission("students", GetStudentBooks))
	http.HandleFunc("/students/books/pay", requirePermission("students", PayStudentBook))
	http.HandleFunc("/students/books/update", requirePermission("students", UpdateStudentBook))
	http.HandleFunc("/students/books/delete", requirePermission("students", DeleteStudentBook))
	http.HandleFunc("/students/remove-from-group", requirePermission("students", RemoveStudentFromGroup))
	http.HandleFunc("/payments/create", requirePermission("payments", CreatePayment))
	http.HandleFunc("/payments/debtors", requirePermission("debtors", GetDebtors))
	http.HandleFunc("/settings/center", requireManager(GetCenterSettings))
	http.HandleFunc("/settings/center/save", requireManager(SaveCenterSettings))
	http.HandleFunc("/payments/list", requirePermission("payments", ListPayments))
	http.HandleFunc("/payments/summary", requirePermission("payments", GetPaymentSummary))
	http.HandleFunc("/students/excel/template", handlers.DownloadExcelTemplate)
	http.HandleFunc("/students/excel/preview", handlers.PreviewStudentsExcel)
	http.HandleFunc("/students/excel/import", requirePermission("students", handlers.ImportStudentsExcel))
	http.HandleFunc("/logout", Logout)

	http.Handle("/css/",
		http.StripPrefix("/css/",
			http.FileServer(http.Dir("../frontend/css"))))

	jsPath := "../frontend/js/app.js"

	fileInfo, err := os.Stat(jsPath)
	if err != nil {
		log.Println("ФАЙЛ ЁФТ НАШУД:", err)
	} else {
		log.Println("ФАЙЛ ЁФТ ШУД:", fileInfo.Size(), "байт")
	}
	wd, err := os.Getwd()
	if err != nil {
		log.Println(err)
	} else {
		log.Println("СЕРВЕР АЗ ИН ПАПКА КОР МЕКУНАД:", wd)
	}
	http.Handle("/js/",
		http.StripPrefix("/js/",
			http.FileServer(http.Dir("../frontend/js"))))

	fmt.Println("Маркази омӯзишӣ фаъол аст!")
	fmt.Println("Суроға: http://localhost:8082")

	err = http.ListenAndServe(":8082", nil)
	if err != nil {
		log.Fatal(err)
	}
}

func loginPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/login" {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, "../frontend/login.html")
}
func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("markaz_session")
	if err != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	sessions.Lock()
	session, exists := sessions.Data[cookie.Value]
	sessions.Unlock()

	if !exists || time.Now().After(session.ExpiresAt) {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	http.ServeFile(w, r, "../frontend/index.html")
}

//log.Fatal(http.ListenAndServe(":8082", nil))
