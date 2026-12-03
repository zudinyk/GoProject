package main

import (
	"log"
	"net/http"

	"Project/internal/handlers"
	"Project/internal/repository"
)

func main() {
	// Инициализация БД
	db, err := repository.InitDB("expenses.db")
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	// Создание репозитория и обработчика
	repo := repository.NewExpenseRepository(db)
	h := handlers.NewHandler(repo)

	mux := http.NewServeMux()

	// Маршруты
	mux.HandleFunc("GET /expenses", h.ExpensesHandler)
	mux.HandleFunc("GET /expenses/add", h.AddHandler)
	mux.HandleFunc("POST /expenses/add", h.AddHandler)
	mux.HandleFunc("GET /expenses/edit", h.EditHandler)
	mux.HandleFunc("POST /expenses/edit", h.EditHandler)
	mux.HandleFunc("POST /expenses/delete", h.DeleteHandler)

	// Статика
	fs := http.FileServer(http.Dir("web/static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Редирект с главной
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
	})

	log.Println("Сервер запущен: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
