package services

import (
	"file-storage-backend/repository"
)

// ExampleFileServiceUsage demonstrates how to use the FileService with different repositories
func ExampleFileServiceUsage() {
	// This is an example function showing how to integrate the FileService
	// with the existing repository layer
	
	// Example 1: Using with PostgreSQL repository
	// postgresRepo := repository.NewPostgresFileRepository(db)
	// service := NewFileService(postgresRepo, FileServiceConfig{
	//     StoragePath:  "/app/storage",
	//     MaxFileSize:  50 * 1024 * 1024, // 50MB
	//     AllowedTypes: []string{"image/jpeg", "image/png", "application/pdf"},
	// })

	// Example 2: Using with cached repository (recommended for production)
	// postgresRepo := repository.NewPostgresFileRepository(db)
	// cachedRepo := repository.NewCachedFileRepository(postgresRepo)
	// service := NewFileService(cachedRepo, FileServiceConfig{
	//     StoragePath:  "/app/storage",
	//     MaxFileSize:  100 * 1024 * 1024, // 100MB
	//     AllowedTypes: []string{
	//         "image/jpeg", "image/png", "image/gif", "image/webp",
	//         "application/pdf", "text/plain", "application/json",
	//     },
	// })

	// Example usage:
	// content := "Hello, World!"
	// reader := strings.NewReader(content)
	// 
	// // Upload file
	// file, err := service.UploadFile(reader, "hello.txt", int64(len(content)), "text/plain")
	// if err != nil {
	//     // Handle error
	//     return
	// }
	//
	// // Download file
	// fileHandle, metadata, err := service.DownloadFile(file.ID)
	// if err != nil {
	//     // Handle error
	//     return
	// }
	// defer fileHandle.Close()
	//
	// // Delete file
	// err = service.DeleteFile(file.ID)
	// if err != nil {
	//     // Handle error
	//     return
	// }
}

// CreateProductionFileService creates a file service configured for production use
func CreateProductionFileService(repo repository.FileRepository) FileServiceInterface {
	// Wrap with caching if not already cached
	var finalRepo repository.FileRepository
	if _, ok := repo.(*repository.CachedFileRepository); !ok {
		finalRepo = repository.NewCachedFileRepository(repo)
	} else {
		finalRepo = repo
	}

	// Production configuration
	config := FileServiceConfig{
		StoragePath:  "/app/storage",
		MaxFileSize:  100 * 1024 * 1024, // 100MB
		AllowedTypes: []string{
			// Images
			"image/jpeg", "image/jpg", "image/png", "image/gif", "image/webp", "image/bmp",
			// Documents
			"application/pdf",
			"application/msword",
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"application/vnd.ms-excel",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			"application/vnd.ms-powerpoint",
			"application/vnd.openxmlformats-officedocument.presentationml.presentation",
			// Text files
			"text/plain", "text/csv", "text/html", "text/css", "text/javascript",
			// Data formats
			"application/json", "application/xml", "application/yaml",
			// Archives
			"application/zip", "application/x-zip-compressed", "application/gzip",
			"application/x-tar", "application/x-7z-compressed",
		},
	}

	return NewFileService(finalRepo, config)
}

// CreateDevelopmentFileService creates a file service configured for development use
func CreateDevelopmentFileService(repo repository.FileRepository) FileServiceInterface {
	// Development configuration - more permissive
	config := FileServiceConfig{
		StoragePath:  "./storage", // Local storage for development
		MaxFileSize:  10 * 1024 * 1024, // 10MB for development
		AllowedTypes: []string{
			"text/plain", "image/jpeg", "image/png", "application/pdf",
			"application/json", "text/csv",
		},
	}

	return NewFileService(repo, config)
}