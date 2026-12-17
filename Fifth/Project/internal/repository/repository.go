package repository

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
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

	// Таблица пользователей
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			email         TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at    TEXT NOT NULL DEFAULT (datetime('now'))
		);`); err != nil {
		return nil, err
	}

	// Таблица сессий
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS sessions (
			token      TEXT PRIMARY KEY,
			user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			expires_at TEXT NOT NULL
		);`); err != nil {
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

	// Таблица трат
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS expenses (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			amount      REAL NOT NULL,
			description TEXT NOT NULL,
			date        TEXT NOT NULL,
			category_id INTEGER REFERENCES categories(id),
			user_id     INTEGER REFERENCES users(id)
		);`); err != nil {
		return nil, err
	}

	// Миграция старых БД: category_id
	if !columnExists(db, "expenses", "category_id") {
		if _, err := db.Exec(
			`ALTER TABLE expenses ADD COLUMN category_id INTEGER REFERENCES categories(id)`,
		); err != nil {
			return nil, err
		}
		log.Println("Миграция: в expenses добавлено поле category_id")
	}

	// Миграция старых БД: user_id
	if !columnExists(db, "expenses", "user_id") {
		if _, err := db.Exec(
			`ALTER TABLE expenses ADD COLUMN user_id INTEGER REFERENCES users(id)`,
		); err != nil {
			return nil, err
		}
		log.Println("Миграция: в expenses добавлено поле user_id")
	}

	// seed категорий
	for _, name := range []string{"Еда", "Транспорт", "Жильё", "Развлечения", "Здоровье", "Прочее"} {
		if _, err := db.Exec(`INSERT OR IGNORE INTO categories (name) VALUES (?)`, name); err != nil {
			return nil, err
		}
	}

	log.Println("База данных инициализирована (users, sessions, categories, expenses)")
	return db, nil
}

func columnExists(db *sql.DB, table, column string) bool {
	var n int
	_ = db.QueryRow(
		`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, column,
	).Scan(&n)
	return n > 0
}