package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"Project/internal/auth"
	"Project/internal/models"
	"Project/internal/repository"
)

// GET /register
func (h *Handler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := h.loadTemplates("register.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
		return
	}
	_ = tmpl.ExecuteTemplate(w, "layout.html", struct{ User *models.User }{})
}

// POST /register
func (h *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Ошибка формы", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	if email == "" || !strings.Contains(email, "@") {
		http.Error(w, "Некорректный email", http.StatusBadRequest)
		return
	}
	if len(password) < 6 {
		http.Error(w, "Пароль должен быть не короче 6 символов", http.StatusBadRequest)
		return
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, "Ошибка обработки пароля", http.StatusInternalServerError)
		return
	}

	user, err := h.users.Create(email, hash)
	if errors.Is(err, repository.ErrUserExists) {
		http.Error(w, "Пользователь с таким email уже существует", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("Ошибка создания пользователя: %v", err)
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}

	// сразу логиним
	if token, err := h.sessions.Create(user.ID); err == nil {
		setSessionCookie(w, token, h.secret)
	}

	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// GET /login
func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	tmpl, err := h.loadTemplates("login.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки шаблона", http.StatusInternalServerError)
		return
	}
	_ = tmpl.ExecuteTemplate(w, "layout.html", struct{ User *models.User }{})
}

// POST /login
func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Ошибка формы", http.StatusBadRequest)
		return
	}

	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	user, err := h.users.GetByEmail(email)
	if err != nil || !auth.CheckPassword(user.PasswordHash, password) {
		// одинаковый ответ, чтобы не палить наличие email
		http.Error(w, "Неверный email или пароль", http.StatusUnauthorized)
		return
	}

	token, err := h.sessions.Create(user.ID)
	if err != nil {
		log.Printf("Ошибка создания сессии: %v", err)
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}
	setSessionCookie(w, token, h.secret)
	http.Redirect(w, r, "/expenses", http.StatusSeeOther)
}

// POST /logout
func (h *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}
	if c, err := r.Cookie("session_token"); err == nil {
		_ = h.sessions.Delete(c.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func setSessionCookie(w http.ResponseWriter, token, secret string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    auth.SignToken(token, secret),
		Path:     "/",
		MaxAge:   7 * 24 * 3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}