package services

import (
	"file-storage-backend/models"
	"io"
	"os"

	"github.com/google/uuid"
)

// FileServiceInterface defines the contract for file operations
type FileServiceInterface interface {
	// UploadFile handles file upload with validation and storage
	UploadFile(reader io.Reader, originalName string, fileSize int64, mimeType string) (*models.File, error)
	
	// GetFile retrieves file metadata by ID
	GetFile(id uuid.UUID) (*models.File, error)
	
	// GetAllFiles retrieves all file metadata
	GetAllFiles() ([]models.File, error)
	
	// DownloadFile opens a file for reading and returns the file handle and metadata
	DownloadFile(id uuid.UUID) (*os.File, *models.File, error)
	
	// DeleteFile removes both file metadata and the physical file
	DeleteFile(id uuid.UUID) error
	
	// FileExists checks if a file exists by ID
	FileExists(id uuid.UUID) (bool, error)
	
	// DetectMimeType attempts to detect MIME type from filename extension
	DetectMimeType(filename string) string
	
	// GetMaxFileSize returns the maximum allowed file size
	GetMaxFileSize() int64
	
	// GetAllowedTypes returns the list of allowed MIME types
	GetAllowedTypes() []string
}