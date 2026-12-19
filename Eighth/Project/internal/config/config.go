package config

import (
	"bufio"
	"log"
	"os"
	"strings"
)

type Config struct {
	Port          string
	DBPath        string
	SessionSecret string
}

// Load читает .env (если существует) и переменные окружения.
// Приоритет: env > .env > значение по умолчанию.
func Load() Config {
	loadDotEnv(".env")

	cfg := Config{
		Port:          getEnv("PORT", "8080"),
		DBPath:        getEnv("DB_PATH", "expenses.db"),
		SessionSecret: getEnv("SESSION_SECRET", ""),
	}
	if cfg.SessionSecret == "" {
		log.Println("ВНИМАНИЕ: SESSION_SECRET не задан, используется небезопасное значение по умолчанию")
		cfg.SessionSecret = "insecure-default-secret"
	}
	return cfg
}

// loadDotEnv — минимальный парсер .env: KEY=VALUE, комментарии через #.
// Не перезаписывает уже существующие переменные окружения.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // .env отсутствует — нормально
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}