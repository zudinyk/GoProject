package repository

import (
	"database/sql"
	"Project/internal/models"
)

type ExpenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

// Create добавляет новую трату
func (r *ExpenseRepository) Create(expense *models.Expense) error {
	query := `INSERT INTO expenses (amount, description, date) VALUES (?, ?, ?)`
	result, err := r.db.Exec(query, expense.Amount, expense.Description, expense.Date)
	if err != nil {
		return err
	}
	// Получаем сгенерированный ID и записываем его в структуру
	id, err := result.LastInsertId()
	if err == nil {
		expense.ID = int(id)
	}
	return nil
}

// GetAll возвращает все траты
func (r *ExpenseRepository) GetAll() ([]models.Expense, error) {
	rows, err := r.db.Query(`SELECT id, amount, description, date FROM expenses ORDER BY date DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var expenses []models.Expense
	for rows.Next() {
		var e models.Expense
		err := rows.Scan(&e.ID, &e.Amount, &e.Description, &e.Date)
		if err != nil {
			return nil, err
		}
		expenses = append(expenses, e)
	}
	return expenses, rows.Err()
}

// GetByID возвращает одну трату по ID
func (r *ExpenseRepository) GetByID(id int) (*models.Expense, error) {
	var e models.Expense
	query := `SELECT id, amount, description, date FROM expenses WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&e.ID, &e.Amount, &e.Description, &e.Date)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// Update обновляет существующую трату
func (r *ExpenseRepository) Update(expense *models.Expense) error {
	query := `UPDATE expenses SET amount = ?, description = ?, date = ? WHERE id = ?`
	_, err := r.db.Exec(query, expense.Amount, expense.Description, expense.Date, expense.ID)
	return err
}

// Delete удаляет трату по ID
func (r *ExpenseRepository) Delete(id int) error {
	_, err := r.db.Exec(`DELETE FROM expenses WHERE id = ?`, id)
	return err
}