package main

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"perpustakaan-api/handler"
	"perpustakaan-api/repository"
	"perpustakaan-api/service"

	"github.com/spf13/viper"
)

func main() {
	// Inisialisasi config
	InitConfig()

	// Inisialisasi repository, service, handler
	categoryRepo := repository.NewCategoryRepository(DB)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	productRepo := repository.NewProductRepository(DB)
	productService := service.NewProductService(productRepo, categoryRepo)
	productHandler := handler.NewProductHandler(productService)

	// Routing Categories
	http.HandleFunc("/categories", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			categoryHandler.GetAll(w, r)
		case "POST":
			categoryHandler.Create(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/categories/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/categories/")
		_, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Method {
		case "GET":
			r.URL.RawQuery = "id=" + idStr
			categoryHandler.GetByID(w, r)
		case "PUT":
			r.URL.RawQuery = "id=" + idStr
			categoryHandler.Update(w, r)
		case "DELETE":
			r.URL.RawQuery = "id=" + idStr
			categoryHandler.Delete(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	// Routing Products
	http.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "GET":
			productHandler.GetAll(w, r)
		case "POST":
			productHandler.Create(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		idStr := strings.TrimPrefix(r.URL.Path, "/products/")
		_, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch r.Method {
		case "GET":
			r.URL.RawQuery = "id=" + idStr
			productHandler.GetByID(w, r)
		case "PUT":
			r.URL.RawQuery = "id=" + idStr
			productHandler.Update(w, r)
		case "DELETE":
			r.URL.RawQuery = "id=" + idStr
			productHandler.Delete(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	port := viper.GetString("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("API Perpustakaan berjalan di http://localhost:%s\n", port)
	http.ListenAndServe(":"+port, nil)
}
