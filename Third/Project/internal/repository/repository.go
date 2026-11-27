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

	// Проверка установки соединения
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Создаем таблицу
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS expenses (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		amount REAL NOT NULL,
		description TEXT NOT NULL,
		date TEXT NOT NULL
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return nil, err
	}

	log.Println("База данных инициализирована, таблица expenses готова.")
	return db, nil
}