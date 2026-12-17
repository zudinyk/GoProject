package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"Project/internal/auth"
	"Project/internal/repository"
)

// GET /api/stats/by-category?date_from=YYYY-MM-DD&date_to=YYYY-MM-DD
func (h *Handler) StatsByCategoryAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	q := r.URL.Query()
	from := validDateOrEmpty(q.Get("date_from"))
	to := validDateOrEmpty(q.Get("date_to"))

	stats, err := h.repo.SumByCategory(user.ID, from, to)
	if err != nil {
		log.Printf("Ошибка статистики по категориям: %v", err)
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}
	if stats == nil {
		stats = []repository.CategoryStat{}
	}
	writeJSON(w, stats)
}

// GET /api/stats/by-month?year=2025
func (h *Handler) StatsByMonthAPI(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	year := time.Now().Year()
	if y, err := strconv.Atoi(r.URL.Query().Get("year")); err == nil && y >= 2000 && y <= 2100 {
		year = y
	}

	stats, err := h.repo.SumByMonth(user.ID, year)
	if err != nil {
		log.Printf("Ошибка статистики по месяцам: %v", err)
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}
	writeJSON(w, stats)
}

// validDateOrEmpty возвращает дату, если она корректна в формате YYYY-MM-DD,
// иначе пустую строку (что означает «граница не задана»).
func validDateOrEmpty(s string) string {
	if s == "" {
		return ""
	}
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return ""
	}
	return s
}

// writeJSON сериализует v в JSON и пишет в ответ.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("Ошибка сериализации JSON: %v", err)
	}
}