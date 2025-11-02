package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	_ "github.com/lib/pq"
)

type Movie struct {
	ID         int    `json:"id"`
	Title      string `json:"title"`
	Year       int    `json:"year"`
	ActorCount int    `json:"actor_count"`
}

var db *sql.DB

func main() {
	var err error
	connStr := "host=localhost user=postgres password=postgres dbname=moviesdb sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/movies", getMoviesHandler)
	log.Println("🚀 Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}

func getMoviesHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	q := r.URL.Query()
	var (
		yearMin, yearMax *int
		limit, offset    *int
	)

	if v := q.Get("year_min"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			yearMin = &n
		}
	}
	if v := q.Get("year_max"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			yearMax = &n
		}
	}
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = &n
		}
	}
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			offset = &n
		}
	}

	query := `
		SELECT m.id, m.title, m.year, COUNT(a.id) AS actor_count
		FROM movies m
		LEFT JOIN actors a ON m.id = a.movie_id
		WHERE 1=1
	`
	params := []interface{}{}
	paramIndex := 1

	if yearMin != nil {
		query += fmt.Sprintf(" AND m.year >= $%d", paramIndex)
		params = append(params, *yearMin)
		paramIndex++
	}
	if yearMax != nil {
		query += fmt.Sprintf(" AND m.year <= $%d", paramIndex)
		params = append(params, *yearMax)
		paramIndex++
	}

	query += " GROUP BY m.id ORDER BY m.year DESC"

	if limit != nil {
		query += fmt.Sprintf(" LIMIT $%d", paramIndex)
		params = append(params, *limit)
		paramIndex++
	}
	if offset != nil {
		query += fmt.Sprintf(" OFFSET $%d", paramIndex)
		params = append(params, *offset)
		paramIndex++
	}

	rows, err := db.Query(query, params...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var movies []Movie
	for rows.Next() {
		var m Movie
		if err := rows.Scan(&m.ID, &m.Title, &m.Year, &m.ActorCount); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		movies = append(movies, m)
	}

	elapsed := time.Since(start)
	w.Header().Set("X-Query-Time", fmt.Sprintf("%.4fs", elapsed.Seconds()))
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(movies)
}
