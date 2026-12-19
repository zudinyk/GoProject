package main

import (
	"log"
	"net/http"

	"Project/internal/auth"
	"Project/internal/config"
	"Project/internal/handlers"
	"Project/internal/middleware"
	"Project/internal/repository"
)

func main() {
	cfg := config.Load()

	db, err := repository.InitDB(cfg.DBPath)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	expenseRepo := repository.NewExpenseRepository(db)
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	h := handlers.NewHandler(expenseRepo, userRepo, sessionRepo, cfg.SessionSecret)

	protected := http.NewServeMux()
	protected.HandleFunc("GET /expenses", h.ExpensesHandler)
	protected.HandleFunc("GET /expenses/add", h.AddHandler)
	protected.HandleFunc("POST /expenses/add", h.AddHandler)
	protected.HandleFunc("GET /expenses/edit", h.EditHandler)
	protected.HandleFunc("POST /expenses/edit", h.EditHandler)
	protected.HandleFunc("POST /expenses/delete", h.DeleteHandler)
	protected.HandleFunc("GET /expenses/export", h.ExportCSVHandler)
	protected.HandleFunc("GET /stats", h.StatsPage)
	protected.HandleFunc("GET /api/stats/by-category", h.StatsByCategoryAPI)
	protected.HandleFunc("GET /api/stats/by-month", h.StatsByMonthAPI)
	protected.HandleFunc("/", h.NotFound)

	authProtected := auth.RequireAuth(protected, sessionRepo, cfg.SessionSecret)

	public := http.NewServeMux()
	public.HandleFunc("GET /register", h.RegisterPage)
	public.HandleFunc("POST /register", h.RegisterHandler)
	public.HandleFunc("GET /login", h.LoginPage)
	public.HandleFunc("POST /login", h.LoginHandler)
	public.HandleFunc("POST /logout", h.LogoutHandler)
	public.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	fs := http.FileServer(http.Dir("web/static"))
	public.Handle("/static/", http.StripPrefix("/static/", fs))

	mux := http.NewServeMux()
	mux.Handle("/expenses", authProtected)
	mux.Handle("/expenses/", authProtected)
	mux.Handle("/stats", authProtected)
	mux.Handle("/api/stats/", authProtected)
	mux.Handle("/", public)

	handler := middleware.Logging(middleware.Recover(mux, h.ServerError))

	log.Printf("Сервер запущен: http://localhost:%s (БД: %s)", cfg.Port, cfg.DBPath)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}