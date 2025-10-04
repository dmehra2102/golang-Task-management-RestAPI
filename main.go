package main

import (
	"log"

	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/api/routes"
	"github.com/dmehra2102/golang-Task-management-RestAPI/internal/config"
	"github.com/dmehra2102/golang-Task-management-RestAPI/pkg/database"
	"github.com/gin-gonic/gin"
)

func main(){
	// Load Configuration
	cfg := config.Load()

	// Initialize Database
	db,err := database.Initialize(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to initialize database:",err)
	}

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()
	routes.SetupRoutes(router,db)

	// Start server
	// Start server
	log.Printf("Server starting on port %s", cfg.Port)
	log.Fatal(router.Run(":" + cfg.Port))
}