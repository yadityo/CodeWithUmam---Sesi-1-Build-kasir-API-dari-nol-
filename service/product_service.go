package service

import (
	"errors"
	"perpustakaan-api/models"
	"perpustakaan-api/repository"
)

type ProductService interface {
	GetAllProducts() ([]models.Product, error)
	GetProductByID(id int) (models.Product, error)
	CreateProduct(product models.Product) error
	UpdateProduct(product models.Product) error
	DeleteProduct(id int) error
}

type productService struct {
	repo         repository.ProductRepository
	categoryRepo repository.CategoryRepository
}

func NewProductService(repo repository.ProductRepository, categoryRepo repository.CategoryRepository) ProductService {
	return &productService{
		repo:         repo,
		categoryRepo: categoryRepo,
	}
}

func (s *productService) GetAllProducts() ([]models.Product, error) {
	return s.repo.GetAll()
}

func (s *productService) GetProductByID(id int) (models.Product, error) {
	return s.repo.GetByID(id)
}

func (s *productService) CreateProduct(product models.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.CategoryID == 0 {
		return errors.New("category id is required")
	}

	// Optional: Check if category exists
	_, err := s.categoryRepo.GetByID(product.CategoryID)
	if err != nil {
		return errors.New("category not found")
	}

	return s.repo.Create(product)
}

func (s *productService) UpdateProduct(product models.Product) error {
	if product.Name == "" {
		return errors.New("product name is required")
	}
	if product.ID == 0 {
		return errors.New("product id is required")
	}

	// Optional: Check if category exists
	if product.CategoryID != 0 {
		_, err := s.categoryRepo.GetByID(product.CategoryID)
		if err != nil {
			return errors.New("category not found")
		}
	}

	return s.repo.Update(product)
}

func (s *productService) DeleteProduct(id int) error {
	return s.repo.Delete(id)
}
