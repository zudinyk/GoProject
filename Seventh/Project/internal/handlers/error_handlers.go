package handlers

import (
	"log"
	"net/http"
)

// NotFound рендерит страницу 404.
func (h *Handler) NotFound(w http.ResponseWriter, r *http.Request) {
	h.renderErrorPage(w, "404.html", http.StatusNotFound)
}

// ServerError рендерит страницу 500.
func (h *Handler) ServerError(w http.ResponseWriter, r *http.Request) {
	h.renderErrorPage(w, "500.html", http.StatusInternalServerError)
}

func (h *Handler) renderErrorPage(w http.ResponseWriter, page string, status int) {
	tmpl, err := h.loadTemplates(page)
	if err != nil {
		log.Printf("Ошибка загрузки шаблона %s: %v", page, err)
		http.Error(w, http.StatusText(status), status)
		return
	}
	w.WriteHeader(status)
	if err := tmpl.ExecuteTemplate(w, "layout.html", struct{ User any }{nil}); err != nil {
		log.Printf("Ошибка рендеринга %s: %v", page, err)
	}
}