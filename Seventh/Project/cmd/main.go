package main

import (
	"log"
	"net/http"

	"Project/internal/auth"
	"Project/internal/handlers"
	"Project/internal/middleware"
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

	// protected — маршруты, требующие авторизации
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
	protected.HandleFunc("/", h.NotFound)

	authProtected := auth.RequireAuth(protected, sessionRepo)

	// публичные маршруты
	public := http.NewServeMux()
	public.HandleFunc("GET /register", h.RegisterPage)
	public.HandleFunc("POST /register", h.RegisterHandler)
	public.HandleFunc("GET /login", h.LoginPage)
	public.HandleFunc("POST /login", h.LoginHandler)
	public.HandleFunc("POST /logout", h.LogoutHandler)
	public.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	// статика
	fs := http.FileServer(http.Dir("web/static"))
	public.Handle("/static/", http.StripPrefix("/static/", fs))

	// всё, что начинается с /expenses, /stats, /api/stats — через auth
	mux := http.NewServeMux()
	mux.Handle("/expenses", authProtected)
	mux.Handle("/expenses/", authProtected)
	mux.Handle("/stats", authProtected)
	mux.Handle("/api/stats/", authProtected)
	mux.Handle("/", public)

	// глобальные middleware: recover (внутри) + logging (снаружи)
	handler := middleware.Logging(middleware.Recover(mux, h.ServerError))

	log.Println("Сервер запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", handler))
}