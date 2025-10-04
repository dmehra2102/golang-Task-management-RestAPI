package routes

import (
	"time"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/api/handlers"
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/api/middleware"
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/repository"
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)

	userService := services.NewUserService(userRepo)
	taskService := services.NewTaskService(taskRepo, categoryRepo)
	categoryService := services.NewCategoryService(categoryRepo)

	authHandler := handlers.NewAuthService(userService)
	taskHandler := handlers.NewTaskHandler(taskService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	healthHandler := handlers.NewHealthHandler()

	// Middlewares
	router.Use(
		middleware.CORSMiddleware(),
		middleware.ErrorHandlerMiddleware(),
		middleware.LoggingMiddleware(),
	)
	router.Use(gin.Recovery())
	router.Use(middleware.RequestTimeoutMiddleware(30 * time.Second))

	v1 := router.Group("/api/v1")

	v1.GET("/health", healthHandler.Health)

	authGroup := v1.Group("/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)

		// Protected auth routes
		authProtected := authGroup.Group("/")
		authProtected.Use(middleware.AuthMiddleware())
		{
			authProtected.GET("/profile", authHandler.GetProfile)
			authProtected.PUT("/profile", authHandler.UpdateProfile)
		}
	}

	categoryGroup := v1.Group("/categories")
	{
		categoryGroup.GET("/", categoryHandler.GetCategories)
		categoryGroup.GET("/:id", categoryHandler.GetCategory)
		categoryGroup.POST("/", categoryHandler.CreateCategory)
		categoryGroup.PUT("/:id", categoryHandler.UpdateCategory)
		categoryGroup.DELETE("/:id", categoryHandler.DeleteCategory)
	}

	taskGroup := v1.Group("/tasks")
	taskGroup.Use(middleware.AuthMiddleware())
	{
		taskGroup.POST("/", taskHandler.CreateTask)
		taskGroup.GET("/", taskHandler.GetTasks)
		taskGroup.GET("/stats", taskHandler.GetTaskStats)
		taskGroup.GET("/:id", taskHandler.GetTask)
		taskGroup.PUT("/:id", taskHandler.UpdateTask)
		taskGroup.DELETE("/:id", taskHandler.DeleteTask)
	}

	router.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(404, gin.H{
			"success": false,
			"message": "Route not found",
		})
	})
}
