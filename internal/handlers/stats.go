package handlers

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"time"
)

// Страница с графиками (/stats)
func StatsPageHandler(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		IsAuth: true,
	}

	tmpl, err := template.ParseFiles("web/templates/layout.html", "web/templates/stats.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.ExecuteTemplate(w, "layout", data)
}

// JSON-эндпоинт: траты по категориям (/api/stats/by-category)
func StatsByCategoryAPI(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int)
	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")

	stats, err := Repo.GetStatsByCategory(userID, from, to)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// JSON-эндпоинт: траты по месяцам (/api/stats/by-month)
func StatsByMonthAPI(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int)
	year := r.URL.Query().Get("year")
	if year == "" {
		year = strconv.Itoa(time.Now().Year())
	}

	stats, err := Repo.GetStatsByMonth(userID, year)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
