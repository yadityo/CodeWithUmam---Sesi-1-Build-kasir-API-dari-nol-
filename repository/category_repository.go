package repository

import (
	"perpustakaan-api/models"
)

type CategoryRepository interface {
	GetAll() ([]models.Category, error)
	GetByID(id int) (models.Category, error)
	Create(category models.Category) error
	Update(category models.Category) error
	Delete(id int) error
}

// Implementasi sederhana menggunakan slice (bisa diganti DB)
type categoryRepository struct {
	categories []models.Category
	lastID     int
}

func NewCategoryRepository() CategoryRepository {
	return &categoryRepository{
		categories: []models.Category{},
		lastID:     0,
	}
}

func (r *categoryRepository) GetAll() ([]models.Category, error) {
	return r.categories, nil
}

func (r *categoryRepository) GetByID(id int) (models.Category, error) {
	for _, c := range r.categories {
		if c.ID == id {
			return c, nil
		}
	}
	return models.Category{}, nil // error handling bisa ditambah
}

func (r *categoryRepository) Create(category models.Category) error {
	r.lastID++
	category.ID = r.lastID
	r.categories = append(r.categories, category)
	return nil
}

func (r *categoryRepository) Update(category models.Category) error {
	for i, c := range r.categories {
		if c.ID == category.ID {
			r.categories[i] = category
			return nil
		}
	}
	return nil // error handling bisa ditambah
}

func (r *categoryRepository) Delete(id int) error {
	for i, c := range r.categories {
		if c.ID == id {
			r.categories = append(r.categories[:i], r.categories[i+1:]...)
			return nil
		}
	}
	return nil // error handling bisa ditambah
}
