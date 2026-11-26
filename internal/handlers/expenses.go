package handlers

import (
	"go-personal-costs/internal/models"
	"go-personal-costs/internal/repository"
	"html/template"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var Repo *repository.ExpenseRepository

type PageData struct {
	IsAuth         bool
	Expenses       []models.Expense
	Categories     []models.Category
	FilterCategory string
	FilterFrom     string
	FilterTo       string
	EditExpense    *models.Expense
	// Поля для вывода ошибок валидации и возврата введённых данных в форму
	Error           string
	FormAmount      string
	FormDescription string
	FormCategoryID  int
	FormDate        string
}

func ExpensesHandler(w http.ResponseWriter, r *http.Request) {
	// Если путь не ровно "/", отдаём кастомную страницу 404
	if r.URL.Path != "/" {
		RenderError(w, http.StatusNotFound, "Запрашиваемая страница не найдена")
		return
	}

	userID := r.Context().Value(UserIDKey).(int)

	if r.Method == http.MethodGet {
		catFilter := r.URL.Query().Get("category")
		fromFilter := r.URL.Query().Get("from")
		toFilter := r.URL.Query().Get("to")

		expensesList, err := Repo.GetFiltered(userID, catFilter, fromFilter, toFilter)
		if err != nil {
			RenderError(w, http.StatusInternalServerError, "Ошибка получения данных из БД")
			return
		}

		categoriesList, err := Repo.GetCategories()
		if err != nil {
			RenderError(w, http.StatusInternalServerError, "Ошибка загрузки категорий")
			return
		}

		data := PageData{
			IsAuth:         true,
			Expenses:       expensesList,
			Categories:     categoriesList,
			FilterCategory: catFilter,
			FilterFrom:     fromFilter,
			FilterTo:       toFilter,
		}

		tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/index.html")
		if err != nil {
			RenderError(w, http.StatusInternalServerError, "Ошибка шаблона")
			return
		}
		tmpl.ExecuteTemplate(w, "layout", data)
		return
	}

	if r.Method == http.MethodPost {
		r.ParseForm()
		amountStr := strings.TrimSpace(r.FormValue("amount"))
		desc := strings.TrimSpace(r.FormValue("description"))
		catIDStr := r.FormValue("category_id")
		dateStr := strings.TrimSpace(r.FormValue("date"))

		amount, errAmount := strconv.ParseFloat(amountStr, 64)
		catID, _ := strconv.Atoi(catIDStr)
		date, errDate := time.Parse("2006-01-02", dateStr)

		// Серверная валидация полей
		var validationErr string
		if errAmount != nil || amount <= 0 {
			validationErr = "Сумма должна быть положительным числом больше нуля."
		} else if desc == "" {
			validationErr = "Описание траты не может быть пустым."
		} else if errDate != nil {
			validationErr = "Укажите корректную дату в формате ГГГГ-ММ-ДД."
		}

		// Если есть ошибка — заново рендерим страницу с текстом ошибки и введёнными данными
		if validationErr != "" {
			expensesList, _ := Repo.GetFiltered(userID, "", "", "")
			categoriesList, _ := Repo.GetCategories()

			data := PageData{
				IsAuth:          true,
				Expenses:        expensesList,
				Categories:      categoriesList,
				Error:           validationErr,
				FormAmount:      amountStr,
				FormDescription: desc,
				FormCategoryID:  catID,
				FormDate:        dateStr,
			}

			w.WriteHeader(http.StatusBadRequest)
			tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/index.html")
			tmpl.ExecuteTemplate(w, "layout", data)
			return
		}

		Repo.Create(userID, amount, desc, date, catID)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
}

func EditHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int)
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		RenderError(w, http.StatusNotFound, "Некорректный ID траты")
		return
	}

	if r.Method == http.MethodGet {
		exp, err := Repo.GetByID(id, userID)
		if err != nil {
			RenderError(w, http.StatusNotFound, "Запись не найдена или у вас нет прав на её просмотр")
			return
		}

		categoriesList, _ := Repo.GetCategories()
		data := PageData{
			IsAuth:      true,
			EditExpense: exp,
			Categories:  categoriesList,
		}

		tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/edit.html")
		tmpl.ExecuteTemplate(w, "layout", data)
		return
	}

	if r.Method == http.MethodPost {
		r.ParseForm()
		amountStr := strings.TrimSpace(r.FormValue("amount"))
		desc := strings.TrimSpace(r.FormValue("description"))
		catID, _ := strconv.Atoi(r.FormValue("category_id"))
		dateStr := strings.TrimSpace(r.FormValue("date"))

		amount, errAmount := strconv.ParseFloat(amountStr, 64)
		date, errDate := time.Parse("2006-01-02", dateStr)

		var validationErr string
		if errAmount != nil || amount <= 0 {
			validationErr = "Сумма должна быть положительным числом."
		} else if desc == "" {
			validationErr = "Описание не может быть пустым."
		} else if errDate != nil {
			validationErr = "Неверный формат даты."
		}

		if validationErr != "" {
			categoriesList, _ := Repo.GetCategories()
			// Возвращаем в форму те значения, которые ввёл пользователь
			tempExp := &models.Expense{
				ID:          id,
				Amount:      amount,
				Description: desc,
				CategoryID:  catID,
				Date:        date,
			}
			data := PageData{
				IsAuth:      true,
				EditExpense: tempExp,
				Categories:  categoriesList,
				Error:       validationErr,
			}
			w.WriteHeader(http.StatusBadRequest)
			tmpl, _ := template.ParseFiles("web/templates/layout.html", "web/templates/edit.html")
			tmpl.ExecuteTemplate(w, "layout", data)
			return
		}

		Repo.Update(id, userID, amount, desc, date, catID)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func DeleteHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int)
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil {
		RenderError(w, http.StatusNotFound, "Некорректный ID для удаления")
		return
	}
	Repo.Delete(id, userID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
