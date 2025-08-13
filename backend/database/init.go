package database

import (
	"log"
	"time"
)

// InitializeDatabase sets up the database connection and runs migrations
func InitializeDatabase() error {
	// Retry connection with exponential backoff
	maxRetries := 5
	baseDelay := time.Second

	for i := 0; i < maxRetries; i++ {
		err := ConnectDatabase()
		if err == nil {
			break
		}

		if i == maxRetries-1 {
			return err
		}

		delay := baseDelay * time.Duration(1<<uint(i)) // Exponential backoff
		log.Printf("Failed to connect to database (attempt %d/%d): %v. Retrying in %v...", 
			i+1, maxRetries, err, delay)
		time.Sleep(delay)
	}

	// Run migrations
	err := RunMigrations()
	if err != nil {
		return err
	}

	log.Println("Database initialized successfully")
	return nil
}