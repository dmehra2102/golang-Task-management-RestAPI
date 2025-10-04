package services

import (
	"errors"
	"time"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/models"
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/repository"
	"gorm.io/gorm"
)

type TaskService struct {
	taskRepo *repository.TaskRepository
	catRespo *repository.CategoryRepository
}

type TaskListResponse struct {
	Tasks []models.TaskResponse `json:"tasks"`
	Total int64                 `json:"total"`
	Page  int                   `json:"page"`
	Limit int                   `json:"limit"`
}

func NewTaskService(taskRepo *repository.TaskRepository, catRepo *repository.CategoryRepository) *TaskService {
	return &TaskService{taskRepo: taskRepo, catRespo: catRepo}
}

func (s *TaskService) CreateTask(userID uint, req models.TaskRequest) (*models.TaskResponse, error) {
	if req.CategoryID > 0 {
		_, err := s.catRespo.GetByID(req.CategoryID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("category not found")
			}
			return nil, err
		}
	}

	task := models.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		UserID:      userID,
		CategoryID:  req.CategoryID,
	}

	if task.Status == "" {
		task.Status = models.TaskStatusTodo
	}
	if task.Priority == "" {
		task.Priority = models.TaskPriorityMedium
	}

	if err := s.taskRepo.Create(&task); err != nil {
		return nil, err
	}

	// Task with category
	createdTask, err := s.taskRepo.GetByID(task.ID)
	if err != nil {
		return nil, err
	}

	response := createdTask.ToResponse()
	return &response, nil
}

func (s *TaskService) GetTasks(userID uint, status string, categoryID uint, page, limit int) (*TaskListResponse, error) {
	offset := (page - 1) * limit

	var tasks []models.Task
	var total int64
	var err error

	if status != "" {
		tasks, total, err = s.taskRepo.GetByUserIDAndStatus(userID, models.TaskStatus(status), limit, offset)
	} else if categoryID > 0 {
		tasks, total, err = s.taskRepo.GetByUserIDAndCategory(userID, categoryID, limit, offset)
	} else {
		tasks, total, err = s.taskRepo.GetByUserID(userID, limit, offset)
	}

	if err != nil {
		return nil, err
	}

	var responses []models.TaskResponse
	for _, task := range tasks {
		responses = append(responses, task.ToResponse())
	}

	return &TaskListResponse{
		Tasks: responses,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *TaskService) GetTask(userID, taskID uint) (*models.TaskResponse, error) {
	task, err := s.taskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	// Check ownership
	if task.UserID != userID {
		return nil, errors.New("task not found")
	}

	response := task.ToResponse()
	return &response, nil
}

func (s *TaskService) DeleteTask(userID, taskID uint) error {
	task, err := s.taskRepo.GetByID(taskID)
	if err != nil {
		return err
	}

	// Check ownership
	if task.UserID != userID {
		return errors.New("task not found")
	}

	return s.taskRepo.Delete(taskID)
}

func (s *TaskService) GetTaskStats(userID uint) (map[string]int64, error) {
	return s.taskRepo.GetStatsByUserID(userID)
}

func (s *TaskService) UpdateTask(userID, taskID uint, req models.TaskRequest) (*models.TaskResponse, error) {
	task, err := s.taskRepo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	// Check ownership
	if task.UserID != userID {
		return nil, errors.New("task not found")
	}

	if req.CategoryID > 0 {
		_, err := s.catRespo.GetByID(req.CategoryID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("category new found")
			}
			return nil, err
		}
	}

	// Update fields
	task.Title = req.Title
	task.Description = req.Description
	task.Priority = req.Priority
	task.DueDate = req.DueDate
	task.CategoryID = req.CategoryID

	// Handle status change
	if req.Status != "" && req.Status != task.Status {
		task.Status = req.Status

		// Set completion time if marking as completed
		if req.Status == models.TaskStatusCompleted && task.CompletedAt == nil {
			now := time.Now()
			task.CompletedAt = &now
		} else if req.Status != models.TaskStatusCompleted {
			task.CompletedAt = nil
		}
	}

	if err := s.taskRepo.Update(task); err != nil {
		return nil, err
	}

	updatedTask, err := s.taskRepo.GetByID(task.ID)
	if err != nil {
		return nil, err
	}

	response := updatedTask.ToResponse()
	return &response, nil
}
