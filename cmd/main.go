package main

import (
	"fmt"
	"go-personal-costs/internal/handlers"
	"go-personal-costs/internal/repository"
	"net/http"
)

func main() {
	repo, err := repository.NewExpenseRepository()
	if err != nil {
		panic(err)
	}
	handlers.Repo = repo

	mux := http.NewServeMux()

	// Публичные маршруты
	mux.HandleFunc("/register", handlers.RegisterHandler)
	mux.HandleFunc("/login", handlers.LoginHandler)
	mux.HandleFunc("/logout", handlers.LogoutHandler)

	// Тестовый маршрут для демонстрации работы RecoverMiddleware (страница 500)
	mux.HandleFunc("/panic", func(w http.ResponseWriter, r *http.Request) {
		panic("Тестовая критическая ошибка сервера!")
	})

	// Защищенные страницы
	mux.HandleFunc("/", handlers.AuthMiddleware(handlers.ExpensesHandler))
	mux.HandleFunc("/edit", handlers.AuthMiddleware(handlers.EditHandler))
	mux.HandleFunc("/delete", handlers.AuthMiddleware(handlers.DeleteHandler))
	mux.HandleFunc("/stats", handlers.AuthMiddleware(handlers.StatsPageHandler))

	// Защищенные JSON API эндпоинты
	mux.HandleFunc("/api/stats/by-category", handlers.AuthMiddleware(handlers.StatsByCategoryAPI))
	mux.HandleFunc("/api/stats/by-month", handlers.AuthMiddleware(handlers.StatsByMonthAPI))

	// Подключаем цепочку глобальных Middleware: сначала перехват паники, затем логирование
	handlerWithMiddleware := handlers.RecoverMiddleware(handlers.LoggingMiddleware(mux))

	fmt.Println("Сервер Этапа 7 (Валидация + Логирование + Recover) запущен на http://localhost:8080")
	err = http.ListenAndServe(":8080", handlerWithMiddleware)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
	}
}
