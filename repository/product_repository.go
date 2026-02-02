package repository

import (
	// "c\project\go-kasir\perpustakaan-api\models"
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
	products []models.Product
	lastID   int
}

func NewProductRepository() ProductRepository {
	return &productRepository{
		products: []models.Product{},
		lastID:   0,
	}
}

func (r *productRepository) GetAll() ([]models.Product, error) {
	return r.products, nil
}

func (r *productRepository) GetByID(id int) (models.Product, error) {
	for _, p := range r.products {
		if p.ID == id {
			return p, nil
		}
	}
	return models.Product{}, nil
}

func (r *productRepository) Create(product models.Product) error {
	r.lastID++
	product.ID = r.lastID
	r.products = append(r.products, product)
	return nil
}

func (r *productRepository) Update(product models.Product) error {
	for i, p := range r.products {
		if p.ID == product.ID {
			r.products[i] = product
			return nil
		}
	}
	return nil
}

func (r *productRepository) Delete(id int) error {
	for i, p := range r.products {
		if p.ID == id {
			r.products = append(r.products[:i], r.products[i+1:]...)
			return nil
		}
	}
	return nil
}
