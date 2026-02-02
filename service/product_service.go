package service

import (
	"perpustakaan-api/models"
	"perpustakaan-api/repository"
)

type ProductWithCategory struct {
	models.Product
	CategoryName string `json:"category_name"`
}

type ProductService interface {
	GetAllProducts() ([]models.Product, error)
	GetProductByID(id int) (ProductWithCategory, error)
	CreateProduct(product models.Product) error
	UpdateProduct(product models.Product) error
	DeleteProduct(id int) error
}

type productService struct {
	repo    repository.ProductRepository
	catRepo repository.CategoryRepository
}

func NewProductService(repo repository.ProductRepository, catRepo repository.CategoryRepository) ProductService {
	return &productService{repo: repo, catRepo: catRepo}
}

func (s *productService) GetAllProducts() ([]models.Product, error) {
	return s.repo.GetAll()
}

func (s *productService) GetProductByID(id int) (ProductWithCategory, error) {
	product, err := s.repo.GetByID(id)
	if err != nil {
		return ProductWithCategory{}, err
	}
	cat, _ := s.catRepo.GetByID(product.CategoryID)
	return ProductWithCategory{
		Product:      product,
		CategoryName: cat.Name,
	}, nil
}

func (s *productService) CreateProduct(product models.Product) error {
	return s.repo.Create(product)
}

func (s *productService) UpdateProduct(product models.Product) error {
	return s.repo.Update(product)
}

func (s *productService) DeleteProduct(id int) error {
	return s.repo.Delete(id)
}
