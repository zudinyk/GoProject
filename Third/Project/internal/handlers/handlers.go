package handlers

import (
	"os"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"Project/internal/models"
	"Project/internal/repository"
)

type Handler struct {
	repo *repository.ExpenseRepository
}

func NewHandler(repo *repository.ExpenseRepository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) loadTemplates(page string) (*template.Template, error) {
    wd, _ := os.Getwd()
    log.Printf("CWD=%s, page=%s", wd, page)
    tmpl, err := template.ParseFiles(
        "web/templates/layout.html",
        "web/templates/"+page,
    )
    if err != nil {
        log.Printf("ParseFiles error: %v", err)
    }
    return tmpl, err
}

// ExpensesHandler отображает список всех трат
func (h *Handler) ExpensesHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := h.loadTemplates("expenses.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
		return
	}

	expenses, err := h.repo.GetAll()
	if err != nil {
		log.Printf("Ошибка получения данных: %v", err)
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	// Передаем в шаблон срез трат
	err = tmpl.ExecuteTemplate(w, "layout.html", expenses)
	if err != nil {
		log.Printf("Ошибка рендеринга: %v", err)
	}
}

// AddHandler обрабатывает GET (показ формы) и POST (сохранение)
func (h *Handler) AddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		tmpl, err := h.loadTemplates("add.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
			return
		}
		if err := tmpl.ExecuteTemplate(w, "layout.html", nil); err != nil {
    log.Printf("Ошибка рендеринга add: %v", err)
}
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Ошибка формы", http.StatusBadRequest)
			return
		}

		amount, err := strconv.ParseFloat(strings.TrimSpace(r.FormValue("amount")), 64)
		if err != nil || amount <= 0 {
			http.Error(w, "Некорректная сумма", http.StatusBadRequest)
			return
		}

		description := strings.TrimSpace(r.FormValue("description"))
		if description == "" || len(description) > 200 {
			http.Error(w, "Некорректное описание", http.StatusBadRequest)
			return
		}

		date := r.FormValue("date")
		if _, err := time.Parse("2006-01-02", date); err != nil {
			http.Error(w, "Некорректная дата", http.StatusBadRequest)
			return
		}

		expense := &models.Expense{
			Amount:      amount,
			Description: description,
			Date:        date,
		}

		if err := h.repo.Create(expense); err != nil {
			log.Printf("Ошибка сохранения: %v", err)
			http.Error(w, "Ошибка сохранения в БД", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
		return
	}

	http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
}

func (h *Handler) EditHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		expense, err := h.repo.GetByID(id)
		if err != nil {
			http.Error(w, "Трата не найдена", http.StatusNotFound)
			return
		}

		tmpl, err := h.loadTemplates("edit.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
			return
		}
		// Передаем одну трату в шаблон
		if err := tmpl.ExecuteTemplate(w, "layout.html", expense); err != nil {
    log.Printf("Ошибка рендеринга edit: %v", err)
}
		return
	}

	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Ошибка формы", http.StatusBadRequest)
			return
		}

		// Валидация (аналогично AddHandler)
		amount, _ := strconv.ParseFloat(strings.TrimSpace(r.FormValue("amount")), 64)
		description := strings.TrimSpace(r.FormValue("description"))
		date := r.FormValue("date")

		expense := &models.Expense{
			ID:          id,
			Amount:      amount,
			Description: description,
			Date:        date,
		}

		if err := h.repo.Update(expense); err != nil {
			log.Printf("Ошибка обновления: %v", err)
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
		return
	}
}

// DeleteHandler удаляет трату (используем POST для безопасности)
func (h *Handler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	if err := h.repo.Delete(id); err != nil {
		log.Printf("Ошибка удаления: %v", err)
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}