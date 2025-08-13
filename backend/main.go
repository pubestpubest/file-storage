package main

import (
	"file-storage-backend/cache"
	"file-storage-backend/database"
	"file-storage-backend/repository"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables from .env file if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database
	if err := database.InitializeDatabase(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDatabase()

	// Initialize Redis cache
	if err := cache.InitializeRedis(); err != nil {
		log.Printf("Warning: Failed to initialize Redis cache: %v", err)
		log.Println("Continuing without cache - performance may be reduced")
	} else {
		defer cache.CloseRedis()
	}

	// Initialize repository with caching
	baseRepo := repository.NewPostgresFileRepository(database.DB)
	fileRepo := repository.NewCachedFileRepository(baseRepo)
	
	// Test repository connection
	files, err := fileRepo.GetAll()
	if err != nil {
		log.Fatalf("Failed to test repository: %v", err)
	}

	log.Printf("Database setup complete. Found %d existing files.", len(files))
	log.Println("Backend is ready for integration with HTTP handlers")

	// Keep the application running for Docker container
	select {}
}