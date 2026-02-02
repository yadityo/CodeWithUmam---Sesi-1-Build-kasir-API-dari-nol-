package repository

import (
	"database/sql"
	"perpustakaan-api/models"
)

type CategoryRepository interface {
	GetAll() ([]models.Category, error)
	GetByID(id int) (models.Category, error)
	Create(category models.Category) error
	Update(category models.Category) error
	Delete(id int) error
}

type categoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) GetAll() ([]models.Category, error) {
	rows, err := r.db.Query("SELECT id, name FROM categories")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func (r *categoryRepository) GetByID(id int) (models.Category, error) {
	var c models.Category
	err := r.db.QueryRow("SELECT id, name FROM categories WHERE id = $1", id).Scan(&c.ID, &c.Name)
	if err != nil {
		return models.Category{}, err
	}
	return c, nil
}

func (r *categoryRepository) Create(category models.Category) error {
	_, err := r.db.Exec("INSERT INTO categories (name) VALUES ($1)", category.Name)
	return err
}

func (r *categoryRepository) Update(category models.Category) error {
	_, err := r.db.Exec("UPDATE categories SET name = $1 WHERE id = $2", category.Name, category.ID)
	return err
}

func (r *categoryRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM categories WHERE id = $1", id)
	return err
}
