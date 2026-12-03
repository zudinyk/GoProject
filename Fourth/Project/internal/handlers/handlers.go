package handlers

import (
	"html/template"
	"log"
	"net/http"
	"os"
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
	tmpl, err := template.ParseFiles(
		"web/templates/layout.html",
		"web/templates/"+page,
	)
	if err != nil {
		wd, _ := os.Getwd()
		log.Printf("ParseFiles error (cwd=%s, page=%s): %v", wd, page, err)
	}
	return tmpl, err
}

// ---------- список ----------

type expensesView struct {
	Expenses   []models.Expense
	Categories []models.Category
	Filter     repository.ExpenseFilter
}

// ExpensesHandler отображает список всех трат
func (h *Handler) ExpensesHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := h.loadTemplates("expenses.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
		return
	}

	filter := parseFilter(r)

	expenses, err := h.repo.GetAll(filter)
	if err != nil {
		log.Printf("Ошибка получения данных: %v", err)
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}
	categories, err := h.repo.GetCategories()
	if err != nil {
		log.Printf("Ошибка получения категорий: %v", err)
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	view := expensesView{
		Expenses:   expenses,
		Categories: categories,
		Filter:     filter,
	}
	if err := tmpl.ExecuteTemplate(w, "layout.html", view); err != nil {
		log.Printf("Ошибка рендеринга: %v", err)
	}
}

// parseFilter читает и валидирует query-параметры фильтра.
func parseFilter(r *http.Request) repository.ExpenseFilter {
	q := r.URL.Query()
	f := repository.ExpenseFilter{}

	if id, err := strconv.Atoi(q.Get("category")); err == nil && id > 0 {
		f.CategoryID = id
	}
	if d := q.Get("date_from"); d != "" {
		if _, err := time.Parse("2006-01-02", d); err == nil {
			f.DateFrom = d
		}
	}
	if d := q.Get("date_to"); d != "" {
		if _, err := time.Parse("2006-01-02", d); err == nil {
			f.DateTo = d
		}
	}
	return f
}

type addView struct {
	Categories []models.Category
}

// AddHandler обрабатывает GET (показ формы) и POST (сохранение)
func (h *Handler) AddHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		categories, err := h.repo.GetCategories()
		if err != nil {
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}
		tmpl, err := h.loadTemplates("add.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
			return
		}
		if err := tmpl.ExecuteTemplate(w, "layout.html", addView{Categories: categories}); err != nil {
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

		categoryID, err := strconv.Atoi(r.FormValue("category_id"))
		if err != nil || categoryID <= 0 {
			http.Error(w, "Не выбрана категория", http.StatusBadRequest)
			return
		}

		expense := &models.Expense{
			Amount:      amount,
			Description: description,
			Date:        date,
			CategoryID:  categoryID,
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

type editView struct {
	Expense    *models.Expense
	Categories []models.Category
}

func (h *Handler) EditHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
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
		categories, err := h.repo.GetCategories()
		if err != nil {
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}

		tmpl, err := h.loadTemplates("edit.html")
		if err != nil {
			http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
			return
		}
		view := editView{Expense: expense, Categories: categories}
		if err := tmpl.ExecuteTemplate(w, "layout.html", view); err != nil {
			log.Printf("Ошибка рендеринга edit: %v", err)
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
		categoryID, err := strconv.Atoi(r.FormValue("category_id"))
		if err != nil || categoryID <= 0 {
			http.Error(w, "Не выбрана категория", http.StatusBadRequest)
			return
		}

		expense := &models.Expense{
			ID:          id,
			Amount:      amount,
			Description: description,
			Date:        date,
			CategoryID:  categoryID,
		}

		if err := h.repo.Update(expense); err != nil {
			log.Printf("Ошибка обновления: %v", err)
			http.Error(w, "Ошибка БД", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/expenses", http.StatusSeeOther)
		return
	}

	http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
}

// DeleteHandler удаляет трату (используем POST для безопасности)
func (h *Handler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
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