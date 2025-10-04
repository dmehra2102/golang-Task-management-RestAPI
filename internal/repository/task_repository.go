package repository

import (
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/models"
	"gorm.io/gorm"
)

type TaskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) Create(task *models.Task) error {
	return r.db.Create(task).Error
}

func (r *TaskRepository) GetByID(id uint) (*models.Task, error) {
	var task models.Task
	err := r.db.Preload("Category").First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) GetByUserID(userID uint, limit, offset int) ([]models.Task, int64, error) {
	var tasks []models.Task
	var total int64

	// Count total tasks for user
	err := r.db.Model(&models.Task{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get tasks with pagination
	err = r.db.Preload("Category").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&tasks).Error

	return tasks, total, err
}

func (r *TaskRepository) GetByUserIDAndStatus(userID uint, status models.TaskStatus, limit, offset int) ([]models.Task, int64, error) {
	var tasks []models.Task
	var total int64

	query := r.db.Where("user_id = ? AND status = ?", userID, status)

	// Count total
	err := query.Model(&models.Task{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get tasks
	err = query.Preload("Category").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&tasks).Error

	return tasks, total, err
}

func (r *TaskRepository) GetByUserIDAndCategory(userID, categoryID uint, limit, offset int) ([]models.Task, int64, error) {
	var tasks []models.Task
	var total int64

	query := r.db.Where("user_id = ? AND category_id = ?", userID, categoryID)

	// Count total
	err := query.Model(&models.Task{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get tasks
	err = query.Preload("Category").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&tasks).Error

	return tasks, total, err
}

func (r *TaskRepository) Update(task *models.Task) error {
	return r.db.Save(task).Error
}

func (r *TaskRepository) Delete(id uint) error {
	return r.db.Delete(&models.Task{}, id).Error
}

func (r *TaskRepository) GetStatsByUserID(userID uint) (map[string]int64, error) {
	stats := make(map[string]int64)

	// Get counts by status
	statuses := []models.TaskStatus{
		models.TaskStatusCancelled,
		models.TaskStatusCompleted,
		models.TaskStatusInProgress,
		models.TaskStatusTodo,
	}

	for _, status := range statuses {
		var count int64
		err := r.db.Model(&models.Task{}).
			Where("user_id = ? AND status = ?", userID, status).
			Count(&count).Error
		if err != nil {
			return nil, err
		}
		stats[string(status)] = count
	}

	// Get total count
	var total int64
	err := r.db.Model(&models.Task{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, err
	}
	stats["total"] = total

	return stats, nil
}
