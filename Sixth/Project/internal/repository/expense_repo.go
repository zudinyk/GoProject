package repository

import (
	"database/sql"
	"strconv"
	"strings"

	"Project/internal/models"
)

// ExpenseRepository — репозиторий для работы с таблицей expenses.
// Все методы, работающие с тратами конкретного пользователя,
// принимают userID и фильтруют по полю user_id.
type ExpenseRepository struct {
	db *sql.DB
}

// ExpenseFilter — набор опциональных фильтров для списка трат.
// Нулевые значения означают «не фильтровать».
type ExpenseFilter struct {
	CategoryID int    // 0 — все категории
	DateFrom   string // YYYY-MM-DD, пусто — без нижней границы
	DateTo     string // YYYY-MM-DD, пусто — без верхней границы
}

// CategoryStat — агрегированная сумма трат по одной категории.
// Используется в JSON-эндпоинте /api/stats/by-category.
type CategoryStat struct {
	CategoryID int     `json:"category_id"`
	Category   string  `json:"category"`
	Total      float64 `json:"total"`
}

// MonthStat — агрегированная сумма трат за один месяц.
// Month — номер месяца 1..12. Используется в /api/stats/by-month.
type MonthStat struct {
	Month int     `json:"month"`
	Total float64 `json:"total"`
}

// NewExpenseRepository создаёт репозиторий трат.
func NewExpenseRepository(db *sql.DB) *ExpenseRepository {
	return &ExpenseRepository{db: db}
}

// Create добавляет новую трату.
// category_id = 0 сохраняется как NULL (см. nullableInt),
// user_id берётся из переданной структуры (проставляется хендлером
// из контекста авторизации).
func (r *ExpenseRepository) Create(expense *models.Expense) error {
	res, err := r.db.Exec(
		`INSERT INTO expenses (amount, description, date, category_id, user_id) VALUES (?, ?, ?, ?, ?)`,
		expense.Amount, expense.Description, expense.Date,
		nullableInt(expense.CategoryID), expense.UserID,
	)
	if err != nil {
		return err
	}
	// Получаем сгенерированный ID и записываем его в структуру
	if id, err := res.LastInsertId(); err == nil {
		expense.ID = int(id)
	}
	return nil
}

// GetAll возвращает все траты пользователя userID с учётом фильтров.
// Имя категории подтягивается через LEFT JOIN categories
// (для старых записей без категории вернётся пустая строка).
func (r *ExpenseRepository) GetAll(userID int, f ExpenseFilter) ([]models.Expense, error) {
	var sb strings.Builder
	sb.WriteString(`
		SELECT e.id, e.amount, e.description, e.date,
		       COALESCE(e.category_id, 0), COALESCE(c.name, ''), COALESCE(e.user_id, 0)
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`)
	args := []any{userID}

	// Условия фильтра добавляются только если заданы.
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

// GetByID возвращает одну трату по ID, но только если она принадлежит userID.
// Чужие траты не отдаются (защита от подмены id в query-параметре).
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

// Update обновляет существующую трату.
// WHERE id = ? AND user_id = ? — пользователь не может изменить чужую запись.
func (r *ExpenseRepository) Update(expense *models.Expense) error {
	_, err := r.db.Exec(
		`UPDATE expenses SET amount = ?, description = ?, date = ?, category_id = ?
		 WHERE id = ? AND user_id = ?`,
		expense.Amount, expense.Description, expense.Date,
		nullableInt(expense.CategoryID), expense.ID, expense.UserID,
	)
	return err
}

// Delete удаляет трату по ID, только если она принадлежит userID.
func (r *ExpenseRepository) Delete(userID, id int) error {
	_, err := r.db.Exec(`DELETE FROM expenses WHERE id = ? AND user_id = ?`, id, userID)
	return err
}

// GetCategories возвращает все категории по алфавиту (для <select> в формах).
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

// SumByCategory возвращает суммы трат пользователя по категориям
// за период [from, to]. Пустые from/to означают отсутствие границы.
// Сортировка — по убыванию суммы (удобно для круговой диаграммы).
func (r *ExpenseRepository) SumByCategory(userID int, from, to string) ([]CategoryStat, error) {
	var sb strings.Builder
	sb.WriteString(`
		SELECT COALESCE(e.category_id, 0), COALESCE(c.name, 'Без категории'), SUM(e.amount)
		FROM expenses e
		LEFT JOIN categories c ON c.id = e.category_id
		WHERE e.user_id = ?`)
	args := []any{userID}

	if from != "" {
		sb.WriteString(` AND e.date >= ?`)
		args = append(args, from)
	}
	if to != "" {
		sb.WriteString(` AND e.date <= ?`)
		args = append(args, to)
	}
	sb.WriteString(` GROUP BY e.category_id, c.name ORDER BY SUM(e.amount) DESC`)

	rows, err := r.db.Query(sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []CategoryStat
	for rows.Next() {
		var s CategoryStat
		if err := rows.Scan(&s.CategoryID, &s.Category, &s.Total); err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

// SumByMonth возвращает суммы трат пользователя по месяцам за указанный год.
// Всегда возвращает 12 элементов (январь..декабрь), включая нулевые месяцы,
// чтобы на столбчатой диаграмме не «прыгали» подписи.
func (r *ExpenseRepository) SumByMonth(userID, year int) ([]MonthStat, error) {
	rows, err := r.db.Query(`
		SELECT CAST(strftime('%m', e.date) AS INTEGER) AS m, SUM(e.amount)
		FROM expenses e
		WHERE e.user_id = ? AND strftime('%Y', e.date) = ?
		GROUP BY m
		ORDER BY m`, userID, strconv.Itoa(year))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Собираем в map, потому что месяцев с тратами может быть меньше 12.
	byMonth := make(map[int]float64)
	for rows.Next() {
		var m int
		var total float64
		if err := rows.Scan(&m, &total); err != nil {
			return nil, err
		}
		byMonth[m] = total
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	result := make([]MonthStat, 12)
	for i := 1; i <= 12; i++ {
		result[i-1] = MonthStat{Month: i, Total: byMonth[i]}
	}
	return result, nil
}

// nullableInt превращает 0 в NULL для необязательного FK (category_id).
func nullableInt(v int) any {
	if v == 0 {
		return nil
	}
	return v
}