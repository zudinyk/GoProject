package auth

import (
	"context"
	"net/http"

	"golang.org/x/crypto/bcrypt"

	"Project/internal/models"
)

type ctxKey int

const userKey ctxKey = 1

// HashPassword возвращает bcrypt-хэш
func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword сравнивает пароль с хэшем
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// WithUser кладёт пользователя в контекст
func WithUser(ctx context.Context, u *models.User) context.Context {
	return context.WithValue(ctx, userKey, u)
}

// UserFromContext достаёт пользователя
func UserFromContext(ctx context.Context) (*models.User, bool) {
	u, ok := ctx.Value(userKey).(*models.User)
	return u, ok
}

// RequireAuth — middleware: пускает только авторизованных,
// иначе 303 на /login. Пользователь кладётся в контекст.
func RequireAuth(next http.Handler, sessions SessionStore) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session_token")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		u, err := sessions.GetUserByToken(c.Value)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(WithUser(r.Context(), u)))
	})
}

// SessionStore — минимальный интерфейс, чтобы не тащить репозиторий в пакет auth
type SessionStore interface {
	GetUserByToken(token string) (*models.User, error)
}