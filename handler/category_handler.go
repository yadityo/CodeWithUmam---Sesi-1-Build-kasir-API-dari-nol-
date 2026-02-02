package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"perpustakaan-api/models"
	"perpustakaan-api/service"
)

type CategoryHandler struct {
	Service service.CategoryService
}

func NewCategoryHandler(service service.CategoryService) *CategoryHandler {
	return &CategoryHandler{Service: service}
}

func (h *CategoryHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	categories, err := h.Service.GetAllCategories()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if categories == nil {
		categories = []models.Category{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	category, err := h.Service.GetCategoryByID(id)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(category)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	json.NewDecoder(r.Body).Decode(&category)
	err := h.Service.CreateCategory(category)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	fmt.Printf("Updating Category ID: %d\n", id)

	var category models.Category
	err := json.NewDecoder(r.Body).Decode(&category)
	if err != nil {
		fmt.Printf("Error decoding category: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	fmt.Printf("Decoded Category: %+v\n", category)

	category.ID = id

	err = h.Service.UpdateCategory(category)
	if err != nil {
		fmt.Printf("Error updating category in service: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		// Return error message and the category object for debugging
		debugResp := map[string]interface{}{
			"error":    err.Error(),
			"category": category,
		}
		json.NewEncoder(w).Encode(debugResp)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	fmt.Printf("Deleting Category ID: %d\n", id)

	err := h.Service.DeleteCategory(id)
	if err != nil {
		fmt.Printf("Error deleting category: %v\n", err)
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		return
	}
	w.WriteHeader(http.StatusOK)
}
