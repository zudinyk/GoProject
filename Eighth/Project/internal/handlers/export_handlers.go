package handlers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"html"
	"log"
	"net/http"
	"strings"
	"time"

	"Project/internal/auth"
	"Project/internal/models"
)

// GET /expenses/export[?format=csv]
// По умолчанию отдаёт .xls (HTML-таблица для Excel): жирные заголовки,
// широкая шапка, дата в текстовом формате (без ########).
// ?format=csv — обычный CSV (CP1251, разделитель ';', без жирного).
func (h *Handler) ExportCSVHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	filter := parseFilter(r)
	expenses, err := h.repo.GetAll(user.ID, filter)
	if err != nil {
		log.Printf("Ошибка экспорта: %v", err)
		http.Error(w, "Ошибка БД", http.StatusInternalServerError)
		return
	}

	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "csv" {
		writeCSV(w, expenses)
		return
	}
	writeXLS(w, expenses)
}

// writeCSV — CSV в Windows-1251, разделитель ';', заголовки обычным шрифтом.
func writeCSV(w http.ResponseWriter, expenses []models.Expense) {
	filename := fmt.Sprintf("expenses_%s.csv", time.Now().Format("2006-01-02_15-04-05"))
	w.Header().Set("Content-Type", "text/csv; charset=windows-1251")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)

	var buf bytes.Buffer
	cw := csv.NewWriter(&buf)
	cw.Comma = ';'

	_ = cw.Write([]string{"Дата", "Категория", "Описание", "Сумма"})
	for _, e := range expenses {
		cat := e.Category
		if cat == "" {
			cat = "Без категории"
		}
		_ = cw.Write([]string{
			e.Date,
			cat,
			e.Description,
			fmt.Sprintf("%.2f", e.Amount),
		})
	}
	cw.Flush()

	_, _ = w.Write(utf8ToCP1251(buf.Bytes()))
}

// writeXLS — HTML-таблица для Excel: жирные заголовки (<th>), заданная ширина
// столбцов, дата как текст (mso-number-format), чтобы не было ########.
func writeXLS(w http.ResponseWriter, expenses []models.Expense) {
	filename := fmt.Sprintf("expenses_%s.xls", time.Now().Format("2006-01-02_15-04-05"))
	w.Header().Set("Content-Type", "application/vnd.ms-excel; charset=windows-1251")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)

	var buf bytes.Buffer
	buf.WriteString(`<html><head><meta http-equiv="Content-Type" content="text/html; charset=windows-1251"></head><body>`)
	buf.WriteString(`<table border="1" cellspacing="0" cellpadding="4">`)

	// Ширина столбцов (в пикселях Excel)
	buf.WriteString(`
		<colgroup>
			<col width="110">
			<col width="150">
			<col width="340">
			<col width="110">
		</colgroup>`)

	// Жирные заголовки
	buf.WriteString(`<tr>
		<th>Дата</th>
		<th>Категория</th>
		<th>Описание</th>
		<th>Сумма</th>
	</tr>`)

	for _, e := range expenses {
		cat := e.Category
		if cat == "" {
			cat = "Без категории"
		}
		// mso-number-format:'\@' — текстовый формат для даты,
		// чтобы Excel не превращал её в число и не показывал ########
		fmt.Fprintf(&buf,
			`<tr>
				<td style="mso-number-format:'\@'">%s</td>
				<td>%s</td>
				<td>%s</td>
				<td style="mso-number-format:'0.00'">%.2f</td>
			</tr>`,
			html.EscapeString(e.Date),
			html.EscapeString(cat),
			html.EscapeString(e.Description),
			e.Amount,
		)
	}
	buf.WriteString(`</table></body></html>`)

	_, _ = w.Write(utf8ToCP1251(buf.Bytes()))
}

// utf8ToCP1251 перекодирует UTF-8 в Windows-1251.
func utf8ToCP1251(src []byte) []byte {
	out := make([]byte, 0, len(src))
	for _, r := range string(src) {
		if r < 0x80 {
			out = append(out, byte(r))
			continue
		}
		if b, ok := cp1251Table[r]; ok {
			out = append(out, b)
		} else {
			out = append(out, '?')
		}
	}
	return out
}

var cp1251Table = map[rune]byte{
	'А': 0xC0, 'Б': 0xC1, 'В': 0xC2, 'Г': 0xC3, 'Д': 0xC4, 'Е': 0xC5,
	'Ж': 0xC6, 'З': 0xC7, 'И': 0xC8, 'Й': 0xC9, 'К': 0xCA, 'Л': 0xCB,
	'М': 0xCC, 'Н': 0xCD, 'О': 0xCE, 'П': 0xCF, 'Р': 0xD0, 'С': 0xD1,
	'Т': 0xD2, 'У': 0xD3, 'Ф': 0xD4, 'Х': 0xD5, 'Ц': 0xD6, 'Ч': 0xD7,
	'Ш': 0xD8, 'Щ': 0xD9, 'Ъ': 0xDA, 'Ы': 0xDB, 'Ь': 0xDC, 'Э': 0xDD,
	'Ю': 0xDE, 'Я': 0xDF,
	'а': 0xE0, 'б': 0xE1, 'в': 0xE2, 'г': 0xE3, 'д': 0xE4, 'е': 0xE5,
	'ж': 0xE6, 'з': 0xE7, 'и': 0xE8, 'й': 0xE9, 'к': 0xEA, 'л': 0xEB,
	'м': 0xEC, 'н': 0xED, 'о': 0xEE, 'п': 0xEF, 'р': 0xF0, 'с': 0xF1,
	'т': 0xF2, 'у': 0xF3, 'ф': 0xF4, 'х': 0xF5, 'ц': 0xF6, 'ч': 0xF7,
	'ш': 0xF8, 'щ': 0xF9, 'ъ': 0xFA, 'ы': 0xFB, 'ь': 0xFC, 'э': 0xFD,
	'ю': 0xFE, 'я': 0xFF,
	'Ё': 0xA8, 'ё': 0xB8,
	'№': 0xB9, '—': 0x97, '–': 0x96, '«': 0xAB, '»': 0xBB,
}