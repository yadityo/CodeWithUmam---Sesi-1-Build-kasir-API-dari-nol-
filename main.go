package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Category struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

var categories = []Category{
	{ID: 1, Name: "Novel", Description: "Buku cerita dan fiksi"},
	{ID: 2, Name: "Teknologi", Description: "Buku programming dan IT"},
	{ID: 3, Name: "Wirausaha", Description: "Buku ternak lele sukses"},
}

func sendJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

func categoriesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		sendJSON(w, categories)
		return
	}

	if r.Method == "POST" {
		var newCategory Category
		err := json.NewDecoder(r.Body).Decode(&newCategory)
		if err != nil {
			http.Error(w, "Request body tidak valid", http.StatusBadRequest)
			return
		}

		newCategory.ID = len(categories) + 1
		categories = append(categories, newCategory)

		w.WriteHeader(http.StatusCreated)
		sendJSON(w, newCategory)
		return
	}

	http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
}

func categoryDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/categories/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID kategori tidak valid", http.StatusBadRequest)
		return
	}

	for i, c := range categories {

		if c.ID == id {

			if r.Method == "GET" {
				sendJSON(w, c)
				return
			}

			if r.Method == "PUT" {
				var updated Category
				err := json.NewDecoder(r.Body).Decode(&updated)
				if err != nil {
					http.Error(w, "Invalid request body", http.StatusBadRequest)
					return
				}

				updated.ID = id
				categories[i] = updated
				sendJSON(w, updated)
				return
			}

			if r.Method == "DELETE" {
				categories = append(categories[:i], categories[i+1:]...)
				sendJSON(w, map[string]string{
					"message": "Kategori berhasil dihapus",
				})
				return
			}

			http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
			return
		}
	}

	http.Error(w, "Kategori tidak ditemukan", http.StatusNotFound)
}

func main() {

	http.HandleFunc("/categories", categoriesHandler)
	http.HandleFunc("/categories/", categoryDetailHandler)

	fmt.Println("API Perpustakaan berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
