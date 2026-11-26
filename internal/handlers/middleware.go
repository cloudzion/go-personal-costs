package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"runtime/debug"
	"time"
)

// Обёртка над ResponseWriter для сохранения HTTP-статуса ответа
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

func (rec *statusRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

// Middleware логирования запросов (метод, путь, статус, время выполнения)
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rec, r)

		duration := time.Since(start)
		log.Printf("[%s] %s — Статус: %d — Время: %v", r.Method, r.URL.Path, rec.statusCode, duration)
	})
}

// Middleware восстановления после паники (recover) -> возвращает страницу 500
func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("КРИТИЧЕСКАЯ ПАНИКА: %v\n%s", err, debug.Stack())
				RenderError(w, http.StatusInternalServerError, fmt.Sprintf("Внутренняя ошибка сервера: %v", err))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Функция отрисовки кастомных страниц ошибок (404 и 500)
func RenderError(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	templateFile := "web/templates/500.html"
	if code == http.StatusNotFound {
		templateFile = "web/templates/404.html"
	}

	tmpl, err := template.ParseFiles("web/templates/layout.html", templateFile)
	if err != nil {
		http.Error(w, message, code)
		return
	}

	data := PageData{
		Error: message,
	}
	tmpl.ExecuteTemplate(w, "layout", data)
}
