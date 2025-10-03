package repository

import (
	"errors"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/models"
	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(category *models.Category) error {
	return r.db.Create(category).Error
}

func (r *CategoryRepository) GetAll() ([]models.Category, error) {
	var categories []models.Category
	err := r.db.Find(&categories).Error
	return categories, err
}

func (r *CategoryRepository) GetByID(id uint) (*models.Category, error) {
	var category models.Category
	err := r.db.Find(&category, id).Error
	return &category, err
}

func (r *CategoryRepository) Update(category *models.Category) error {
	return r.db.Save(category).Error
}

func (r *CategoryRepository) Delete(id uint) error {
	var taskCount int64
	err := r.db.Model(&models.Task{}).Where("category_id = ?", id).Count(&taskCount).Error
	if err != nil {
		return err
	}

	if taskCount > 0 {
		return errors.New("can't delete category, tasks exist")
	}

	return r.db.Delete(&models.Category{}, id).Error
}

func (r *CategoryRepository) ExistsByName(name string) (bool, error) {
	var count int64
	err := r.db.Model(&models.Category{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

func (r *CategoryRepository) GetWithTaskCounts() ([]models.CategoryResponse, error) {
	var categories []models.Category
	err := r.db.Find(&categories).Error
	if err != nil {
		return nil, err
	}

	var responses []models.CategoryResponse
	for _, category := range categories {
		var taskCount int64
		r.db.Model(&models.Task{}).Where("category_id = ?", category.ID).Count(&taskCount)

		response := category.ToResponse()
		response.TaskCount = taskCount
		responses = append(responses, response)
	}

	return responses, nil
}
