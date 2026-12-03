package repository

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite" // Анонимный импорт для регистрации драйвера
)

// InitDB открывает базу данных и создает таблицу, если её нет
func InitDB(filepath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Таблица категорий
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS categories (
			id   INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE
		);`); err != nil {
		return nil, err
	}

	// Таблица трат (для новых установок — сразу с category_id)
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS expenses (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			amount      REAL NOT NULL,
			description TEXT NOT NULL,
			date        TEXT NOT NULL,
			category_id INTEGER REFERENCES categories(id)
		);`); err != nil {
		return nil, err
	}

	// Миграция старых БД: добавляем category_id, если её ещё нет
	var colCount int
	if err := db.QueryRow(
		`SELECT COUNT(*) FROM pragma_table_info('expenses') WHERE name = 'category_id'`,
	).Scan(&colCount); err != nil {
		return nil, err
	}
	if colCount == 0 {
		if _, err := db.Exec(
			`ALTER TABLE expenses ADD COLUMN category_id INTEGER REFERENCES categories(id)`,
		); err != nil {
			return nil, err
		}
		log.Println("Миграция: в expenses добавлено поле category_id")
	}

	// Базовые категории (идемпотентно)
	seeds := []string{"Еда", "Транспорт", "Жильё", "Развлечения", "Здоровье", "Прочее"}
	for _, name := range seeds {
		if _, err := db.Exec(`INSERT OR IGNORE INTO categories (name) VALUES (?)`, name); err != nil {
			return nil, err
		}
	}

	log.Println("База данных инициализирована (categories + expenses)")
	return db, nil
}