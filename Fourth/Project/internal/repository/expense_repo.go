package repository

import (
	"database/sql"
	"strings"

	"Project/internal/models"
)

type ExpenseRepository struct {
	db *sql.DB
}

// ExpenseFilter — набор опциональных фильтров для списка трат.
type ExpenseFilter struct {
	CategoryID int
	DateFrom   string // YYYY-MM-DD
	DateTo     string // YYYY-MM-DD
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

// Create добавляет новую трату
func (r *ExpenseRepository) Create(expense *models.Expense) error {
	query := `INSERT INTO expenses (amount, description, date, category_id) VALUES (?, ?, ?, ?)`
	args := []any{expense.Amount, expense.Description, expense.Date, nullableInt(expense.CategoryID)}
	result, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}
	if id, err := result.LastInsertId(); err == nil {
		expense.ID = int(id)
	}
	return nil
}

// GetAll возвращает список трат с учётом фильтров и именем категории
func (r *ExpenseRepository) GetAll(f ExpenseFilter) ([]models.Expense, error) {
	var sb strings.Builder
	sb.WriteString(`
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0), COALESCE(c.name, '')
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE 1=1`)

	var args []any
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
		if err := rows.Scan(&e.ID, &e.Amount, &e.Description, &e.Date, &e.CategoryID, &e.Category); err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	return expenses, rows.Err()
}

// GetByID возвращает одну трату с именем категории
func (r *ExpenseRepository) GetByID(id int) (*models.Expense, error) {
	var e models.Expense
	err := r.db.QueryRow(`
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0), COALESCE(c.name, '')
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.id = ?`, id).
		Scan(&e.ID, &e.Amount, &e.Description, &e.Date, &e.CategoryID, &e.Category)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// Update обновляет существующую трату
func (r *ExpenseRepository) Update(expense *models.Expense) error {
	_, err := r.db.Exec(
		`UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ? WHERE id = ?`,
		expense.Amount, expense.Description, expense.Date,
		nullableInt(expense.CategoryID), expense.ID,
	)
	return err
}

// Delete удаляет трату по ID
func (r *ExpenseRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM expenses WHERE id = ?`, id)
	return err
}

// GetCategories возвращает все категории 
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