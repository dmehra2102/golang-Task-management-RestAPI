package services

import (
	"errors"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/models"
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/repository"
	"github.com/dmehra2102/golang-Task-management-RestAPI/pkg/auth"
	"gorm.io/gorm"
)

type UserService struct {
	userRepo *repository.UserRepository
}

type AuthResponse struct {
	User         models.UserResponse
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) Register(req models.UserRequest) (*AuthResponse, error) {
	existsByEmail, err := s.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return nil, err
	}
	if existsByEmail {
		return nil, errors.New("user with this email already exists")
	}

	existsByUsername, err := s.userRepo.ExistsByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if existsByUsername {
		return nil, errors.New("user with this username already exists")
	}

	// create user
	user := models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
		FullName: req.FullName,
	}

	// Hash password
	if err := user.HashPassword(); err != nil {
		return nil, err
	}

	// Save user
	if err = s.userRepo.Create(&user); err != nil {
		return nil, err
	}

	// generate tokens
	accessToken, err := auth.GenerateJWT(user.ID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := auth.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *UserService) Login(req models.LoginRequest) (*AuthResponse, error) {
	// Find user
	user, err := s.userRepo.GetByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	// Check password
	if err := user.CheckPassword(req.Password); err != nil {
		return nil, errors.New("invalid email or password")
	}

	accessToken, err := auth.GenerateJWT(user.ID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := auth.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		User:         user.ToResponse(),
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *UserService) GetProfile(userID uint) (*models.UserResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	resp := user.ToResponse()
	return &resp, nil
}

func (s *UserService) UpdateProfile(userID uint, req models.UserRequest) (*models.UserResponse, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	// Update fields
	user.Username = req.Username
	user.Email = req.Email
	user.FullName = req.FullName

	if req.Password != "" {
		user.Password = req.Password
		if err := user.HashPassword(); err != nil {
			return nil, err
		}
	}

	// Save changes
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}

	response := user.ToResponse()
	return &response, nil
}
