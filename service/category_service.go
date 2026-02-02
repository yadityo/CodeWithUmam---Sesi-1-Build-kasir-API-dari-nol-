package service

import (
	"errors"
	"perpustakaan-api/models"
	"perpustakaan-api/repository"
)

type CategoryService interface {
	GetAllCategories() ([]models.Category, error)
	GetCategoryByID(id int) (models.Category, error)
	CreateCategory(category models.Category) error
	UpdateCategory(category models.Category) error
	DeleteCategory(id int) error
}

type categoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

func (s *categoryService) GetAllCategories() ([]models.Category, error) {
	return s.repo.GetAll()
}

func (s *categoryService) GetCategoryByID(id int) (models.Category, error) {
	return s.repo.GetByID(id)
}

func (s *categoryService) CreateCategory(category models.Category) error {
	if category.Name == "" {
		return errors.New("category name is required")
	}
	return s.repo.Create(category)
}

func (s *categoryService) UpdateCategory(category models.Category) error {
	if category.Name == "" {
		return errors.New("category name is required")
	}
	if category.ID == 0 {
		return errors.New("category id is required")
	}
	return s.repo.Update(category)
}

func (s *categoryService) DeleteCategory(id int) error {
	return s.repo.Delete(id)
}
