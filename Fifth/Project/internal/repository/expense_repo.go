package repository

import (
	"database/sql"
	"strings"

	"Project/internal/models"
)

type ExpenseRepository struct {
	db *sql.DB
}

type ExpenseFilter struct {
	CategoryID int
	DateFrom   string
	DateTo     string
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

func (r *ExpenseRepository) Create(expense *models.Expense) error {
	res, err := r.db.Exec(
		`INSERT INTO expenses (amount, description, date, category_id, user_id) VALUES (?, ?, ?, ?, ?)`,
		expense.Amount, expense.Description, expense.Date,
		nullableInt(expense.CategoryID), expense.UserID,
	)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		expense.ID = int(id)
	}
	return nil
}

// GetAll возвращает траты конкретного пользователя с учётом фильтров
func (r *ExpenseRepository) GetAll(userID int, f ExpenseFilter) ([]models.Expense, error) {
	var sb strings.Builder
	sb.WriteString(`
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0), COALESCE(c.name, ''), COALESCE(e.user_id, 0)
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`)
	args := []any{userID}

	if f.CategoryID > 0 {
		sb.WriteString(` AND e.category_id = ?`)
		args = append(args, f.CategoryID)
	}
	if f.DateFrom != "" {
		sb.WriteString(` AND e.date >= ?`)
		args = append(args, f.DateFrom)
	}
	if f.DateTo != "" {
		sb.WriteString(` AND e.date <= ?`)
		args = append(args, f.DateTo)
	}
	sb.WriteString(` ORDER BY e.date DESC, e.id DESC`)

	rows, err := r.db.Query(sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []models.Expense
	for rows.Next() {
		var e models.Expense
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &e.Date,
			&e.CategoryID, &e.Category, &e.UserID); err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	return expenses, rows.Err()
}

// GetByID возвращает трату пользователя (кроме чужих)
func (r *ExpenseRepository) GetByID(userID, id int) (*models.Expense, error) {
	var e models.Expense
	err := r.db.QueryRow(`
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0), COALESCE(c.name, ''), COALESCE(e.user_id, 0)
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.id = ? AND e.user_id = ?`, id, userID).
		Scan(&e.ID, &e.Amount, &e.Description, &e.Date,
			&e.CategoryID, &e.Category, &e.UserID)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *ExpenseRepository) Update(expense *models.Expense) error {
	_, err := r.db.Exec(
		`UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ?
		 WHERE id = ? AND user_id = ?`,
		expense.Amount, expense.Description, expense.Date,
		nullableInt(expense.CategoryID), expense.ID, expense.UserID,
	)
	return err
}

func (r *ExpenseRepository) Delete(userID, id int) error {
	_, err := r.db.Exec(`DELETE FROM expenses WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

func (r *ExpenseRepository) GetCategories() ([]models.Category, error) {
	rows, err := r.db.Query(`SELECT id, name FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func nullableInt(v int) any {
	if v == 0 {
		return nil
	}
	return v
}