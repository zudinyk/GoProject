package main

import (
	"log"
	"net/http"

	"Project/internal/auth"
	"Project/internal/handlers"
	"Project/internal/repository"
)

func main() {
	db, err := repository.InitDB("expenses.db")
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	expenseRepo := repository.NewExpenseRepository(db)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	h := handlers.NewHandler(expenseRepo, userRepo, sessionRepo)

	mux := http.NewServeMux()

	// публичные
	mux.HandleFunc("GET /register", h.RegisterPage)
	mux.HandleFunc("POST /register", h.RegisterHandler)
	mux.HandleFunc("GET /login", h.LoginPage)
	mux.HandleFunc("POST /login", h.LoginHandler)
	mux.HandleFunc("POST /logout", h.LogoutHandler)

	// защищённые (за middleware RequireAuth)
	protected := http.NewServeMux()
	protected.HandleFunc("GET /expenses", h.ExpensesHandler)
	protected.HandleFunc("GET /expenses/add", h.AddHandler)
	protected.HandleFunc("POST /expenses/add", h.AddHandler)
	protected.HandleFunc("GET /expenses/edit", h.EditHandler)
	protected.HandleFunc("POST /expenses/edit", h.EditHandler)
	protected.HandleFunc("POST /expenses/delete", h.DeleteHandler)
	protected.HandleFunc("GET /stats", h.StatsPage)
	protected.HandleFunc("GET /api/stats/by-category", h.StatsByCategoryAPI)
	protected.HandleFunc("GET /api/stats/by-month", h.StatsByMonthAPI)

	mux.Handle("/expenses", auth.RequireAuth(protected, sessionRepo))
	mux.Handle("/expenses/", auth.RequireAuth(protected, sessionRepo))
	mux.Handle("/stats", auth.RequireAuth(protected, sessionRepo))
	mux.Handle("/api/stats/", auth.RequireAuth(protected, sessionRepo))

	// статика
	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// редирект с главной
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	log.Println("Сервер запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}