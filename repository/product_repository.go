package repository

import (
	"database/sql"
	"perpustakaan-api/models"
)

type ProductRepository interface {
	GetAll() ([]models.Product, error)
	GetByID(id int) (models.Product, error)
	Create(product models.Product) error
	Update(product models.Product) error
	Delete(id int) error
}

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) GetAll() ([]models.Product, error) {
	query := `
		SELECT p.id, p.name, p.category_id, c.name as category_name 
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
	`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		var categoryName sql.NullString
		if err := rows.Scan(&p.ID, &p.Name, &p.CategoryID, &categoryName); err != nil {
			return nil, err
		}
		if categoryName.Valid {
			p.CategoryName = categoryName.String
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *productRepository) GetByID(id int) (models.Product, error) {
	query := `
		SELECT p.id, p.name, p.category_id, c.name as category_name 
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1
	`
	var p models.Product
	var categoryName sql.NullString
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.CategoryID, &categoryName)
	if err != nil {
		return models.Product{}, err
	}
	if categoryName.Valid {
		p.CategoryName = categoryName.String
	}
	return p, nil
}

func (r *productRepository) Create(product models.Product) error {
	_, err := r.db.Exec("INSERT INTO products (name, category_id) VALUES ($1, $2)", product.Name, product.CategoryID)
	return err
}

func (r *productRepository) Update(product models.Product) error {
	_, err := r.db.Exec("UPDATE products SET name = $1, category_id = $2 WHERE id = $3", product.Name, product.CategoryID, product.ID)
	return err
}

func (r *productRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM products WHERE id = $1", id)
	return err
}
