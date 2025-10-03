package services

import (
	"errors"
	"fmt"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/models"
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/repository"
	"gorm.io/gorm"
)

type CategoryService struct {
	catRepo *repository.CategoryRepository
}

func NewCategoryService(repo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{catRepo: repo}
}

func (s *CategoryService) CreateCategory(req models.CategoryRequest) (*models.CategoryResponse, error) {
	// 1. Check category Name already exists
	exists, err := s.catRepo.ExistsByName(req.Name)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errors.New("category with this name already exists")
	}

	category := &models.Category{
		Name:        req.Name,
		Color:       req.Color,
		Description: req.Description,
	}

	if err := s.catRepo.Create(category); err != nil {
		return nil, err
	}

	repsponse := category.ToResponse()
	return &repsponse, nil
}

func (s *CategoryService) GetCategories() ([]models.CategoryResponse, error) {
	return s.catRepo.GetWithTaskCounts()
}

func (s *CategoryService) GetCategory(id uint) (*models.CategoryResponse, error) {
	category, err := s.catRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	response := category.ToResponse()
	return &response, nil
}

func (s *CategoryService) UpdateCategory(id uint, req models.CategoryRequest) (*models.CategoryResponse, error) {
	category, err := s.catRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if req.Name != category.Name {
		exists, err := s.catRepo.ExistsByName(req.Name)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, fmt.Errorf("category with this name already exists")
		}
	}

	category.Color = req.Color
	category.Description = req.Description

	if err := s.catRepo.Update(category); err != nil {
		return nil, err
	}

	response := category.ToResponse()
	return &response, nil
}

func (s *CategoryService) DeleteCategory(id uint) error {
	_, err := s.catRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("category not found")
		}
		return err
	}

	return s.catRepo.Delete(id)
}
