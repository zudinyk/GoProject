package handlers

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"Project/internal/auth"
	"Project/internal/models"
	"Project/internal/repository"
)

type Handler struct {
	repo     *repository.ExpenseRepository
	users    *repository.UserRepository
	sessions *repository.SessionRepository
	secret   string
}

func NewHandler(repo *repository.ExpenseRepository,
	users *repository.UserRepository,
	sessions *repository.SessionRepository,
	secret string) *Handler {
	return &Handler{repo: repo, users: users, sessions: sessions, secret: secret}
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
	User       *models.User
}

func (h *Handler) ExpensesHandler(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	tmpl, err := h.loadTemplates("expenses.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
		return
	}

	filter := parseFilter(r)
	expenses, err := h.repo.GetAll(user.ID, filter)
	if err != nil {
		log.Printf("Ошибка получения данных: %v", err)
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}
	categories, err := h.repo.GetCategories()
	if err != nil {
		http.Error(w, "Ошибка базы данных", http.StatusInternalServerError)
		return
	}

	view := expensesView{Expenses: expenses, Categories: categories, Filter: filter, User: user}
	if err := tmpl.ExecuteTemplate(w, "layout.html", view); err != nil {
		log.Printf("Ошибка рендеринга: %v", err)
	}
}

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

// ---------- добавление ----------

type addView struct {
	Categories []models.Category
	User       *models.User
	Form       expenseForm
	Errors     expenseFormErrors
}

func (h *Handler) AddHandler(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	if r.Method == http.MethodGet {
		h.renderAdd(w, user, expenseForm{}, expenseFormErrors{})
		return
	}

	if r.Method == http.MethodPost {
		expense, form, errs := validateExpenseForm(r)
		if len(errs) > 0 {
			h.renderAdd(w, user, form, errs)
			return
		}
		expense.UserID = user.ID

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

func (h *Handler) renderAdd(w http.ResponseWriter, user *models.User,
	form expenseForm, errs expenseFormErrors) {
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
	view := addView{Categories: categories, User: user, Form: form, Errors: errs}
	if err := tmpl.ExecuteTemplate(w, "layout.html", view); err != nil {
		log.Printf("Ошибка рендеринга add: %v", err)
	}
}

// ---------- редактирование ----------

type editView struct {
	Expense    *models.Expense
	Categories []models.Category
	User       *models.User
	Form       expenseForm
	Errors     expenseFormErrors
}

func (h *Handler) EditHandler(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())

	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		expense, err := h.repo.GetByID(user.ID, id)
		if err != nil {
			http.Error(w, "Трата не найдена", http.StatusNotFound)
			return
		}
		form := expenseForm{
			Amount:      strconv.FormatFloat(expense.Amount, 'f', 2, 64),
			Description: expense.Description,
			Date:        expense.Date,
			CategoryID:  strconv.Itoa(expense.CategoryID),
		}
		h.renderEdit(w, user, expense, form, expenseFormErrors{})
		return
	}

	if r.Method == http.MethodPost {
		expense, form, errs := validateExpenseForm(r)
		expense.ID = id
		expense.UserID = user.ID

		if len(errs) > 0 {
			h.renderEdit(w, user, expense, form, errs)
			return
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

func (h *Handler) renderEdit(w http.ResponseWriter, user *models.User,
	expense *models.Expense, form expenseForm, errs expenseFormErrors) {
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
	view := editView{
		Expense: expense, Categories: categories,
		User: user, Form: form, Errors: errs,
	}
	if err := tmpl.ExecuteTemplate(w, "layout.html", view); err != nil {
		log.Printf("Ошибка рендеринга edit: %v", err)
	}
}

// ---------- удаление ----------

func (h *Handler) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	user, _ := auth.UserFromContext(r.Context())
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}
	if err := h.repo.Delete(user.ID, id); err != nil {
		log.Printf("Ошибка удаления: %v", err)
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// ---------- статистика ----------

type statsView struct {
	User *models.User
}

// StatsPage отображает страницу «Статистика».
func (h *Handler) StatsPage(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	tmpl, err := h.loadTemplates("stats.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "layout.html", statsView{User: user}); err != nil {
		log.Printf("Ошибка рендеринга stats: %v", err)
	}
}