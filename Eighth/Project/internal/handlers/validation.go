package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"Project/internal/models"
)

// expenseForm — «сырые» значения формы, чтобы вернуть их в шаблон при ошибке.
type expenseForm struct {
	Amount      string
	Description string
	Date        string
	CategoryID  string
}

// expenseFormErrors — ошибки по полям. Ключ — имя поля формы.
type expenseFormErrors map[string]string

// validateExpenseForm проверяет все поля формы и возвращает:
//   - распарсенную модель (валидные поля),
//   - сырые значения для повторного рендера,
//   - карту ошибок (пустая = всё ок).
func validateExpenseForm(r *http.Request) (*models.Expense, expenseForm, expenseFormErrors) {
	_ = r.ParseForm()

	form := expenseForm{
		Amount:      strings.TrimSpace(r.FormValue("amount")),
		Description: strings.TrimSpace(r.FormValue("description")),
		Date:        strings.TrimSpace(r.FormValue("date")),
		CategoryID:  strings.TrimSpace(r.FormValue("category_id")),
	}
	errs := expenseFormErrors{}
	expense := &models.Expense{}

	// --- amount ---
	amount, err := strconv.ParseFloat(form.Amount, 64)
	if err != nil {
		errs["amount"] = "Сумма должна быть числом"
	} else if amount <= 0 {
		errs["amount"] = "Сумма должна быть больше нуля"
	} else if amount > 1_000_000_000 {
		errs["amount"] = "Слишком большая сумма"
	} else {
		expense.Amount = amount
	}

	// --- description ---
	if form.Description == "" {
		errs["description"] = "Описание обязательно"
	} else if len([]rune(form.Description)) > 200 {
		errs["description"] = "Описание не должно превышать 200 символов"
	} else {
		expense.Description = form.Description
	}

	// --- date ---
	if form.Date == "" {
		errs["date"] = "Дата обязательна"
	} else if _, err := time.Parse("2006-01-02", form.Date); err != nil {
		errs["date"] = "Некорректная дата (ожидается ГГГГ-ММ-ДД)"
	} else {
		expense.Date = form.Date
	}

	// --- category_id ---
	categoryID, err := strconv.Atoi(form.CategoryID)
	if err != nil || categoryID <= 0 {
		errs["category_id"] = "Выберите категорию"
	} else {
		expense.CategoryID = categoryID
	}

	return expense, form, errs
}