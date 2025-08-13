package services

import (
	"errors"
	"file-storage-backend/models"
	"file-storage-backend/repository"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

// FileService handles file operations
type FileService struct {
	fileRepo    repository.FileRepository
	storagePath string
	maxFileSize int64
	allowedTypes []string
}

// FileServiceConfig holds configuration for the file service
type FileServiceConfig struct {
	StoragePath  string
	MaxFileSize  int64    // in bytes
	AllowedTypes []string // MIME types
}

// NewFileService creates a new file service instance
func NewFileService(fileRepo repository.FileRepository, config FileServiceConfig) *FileService {
	// Set default values if not provided
	if config.StoragePath == "" {
		config.StoragePath = "/app/storage"
	}
	if config.MaxFileSize == 0 {
		config.MaxFileSize = 100 * 1024 * 1024 // 100MB default
	}
	if len(config.AllowedTypes) == 0 {
		// Default allowed types - common file types
		config.AllowedTypes = []string{
			"image/jpeg", "image/png", "image/gif", "image/webp",
			"application/pdf", "text/plain", "text/csv",
			"application/json", "application/xml",
			"application/zip", "application/x-zip-compressed",
			"application/msword", "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"application/vnd.ms-excel", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		}
	}

	return &FileService{
		fileRepo:     fileRepo,
		storagePath:  config.StoragePath,
		maxFileSize:  config.MaxFileSize,
		allowedTypes: config.AllowedTypes,
	}
}

// UploadFile handles file upload with validation and storage
func (fs *FileService) UploadFile(reader io.Reader, originalName string, fileSize int64, mimeType string) (*models.File, error) {
	// Validate file size
	if err := fs.validateFileSize(fileSize); err != nil {
		return nil, err
	}

	// Validate MIME type
	if err := fs.validateMimeType(mimeType); err != nil {
		return nil, err
	}

	// Generate unique filename
	fileID := uuid.New()
	ext := filepath.Ext(originalName)
	filename := fmt.Sprintf("%s%s", fileID.String(), ext)
	filePath := filepath.Join(fs.storagePath, filename)

	// Ensure storage directory exists
	if err := os.MkdirAll(fs.storagePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	// Create the file
	file, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	// Copy data to file with size limit
	written, err := io.CopyN(file, reader, fs.maxFileSize+1)
	if err != nil && err != io.EOF {
		// Clean up the file if copy failed
		os.Remove(filePath)
		return nil, fmt.Errorf("failed to write file: %w", err)
	}

	// Check if file exceeded size limit during copy
	if written > fs.maxFileSize {
		os.Remove(filePath)
		return nil, fmt.Errorf("file size exceeds maximum allowed size of %d bytes", fs.maxFileSize)
	}

	// Create file metadata
	fileModel := &models.File{
		ID:           fileID,
		Filename:     filename,
		OriginalName: originalName,
		FileSize:     written,
		MimeType:     mimeType,
		FilePath:     filePath,
		UploadDate:   time.Now(),
	}

	// Save metadata to database
	if err := fs.fileRepo.Create(fileModel); err != nil {
		// Clean up the file if database save failed
		os.Remove(filePath)
		return nil, fmt.Errorf("failed to save file metadata: %w", err)
	}

	return fileModel, nil
}

// GetFile retrieves file metadata by ID
func (fs *FileService) GetFile(id uuid.UUID) (*models.File, error) {
	return fs.fileRepo.GetByID(id)
}

// GetAllFiles retrieves all file metadata
func (fs *FileService) GetAllFiles() ([]models.File, error) {
	return fs.fileRepo.GetAll()
}

// DownloadFile opens a file for reading and returns the file handle
func (fs *FileService) DownloadFile(id uuid.UUID) (*os.File, *models.File, error) {
	// Get file metadata
	fileModel, err := fs.fileRepo.GetByID(id)
	if err != nil {
		return nil, nil, fmt.Errorf("file not found: %w", err)
	}

	// Check if file exists on disk
	if _, err := os.Stat(fileModel.FilePath); os.IsNotExist(err) {
		return nil, nil, errors.New("file not found on disk")
	}

	// Open file for reading
	file, err := os.Open(fileModel.FilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}

	return file, fileModel, nil
}

// DeleteFile removes both file metadata and the physical file
func (fs *FileService) DeleteFile(id uuid.UUID) error {
	// Get file metadata first
	fileModel, err := fs.fileRepo.GetByID(id)
	if err != nil {
		return fmt.Errorf("file not found: %w", err)
	}

	// Delete from database first
	if err := fs.fileRepo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete file metadata: %w", err)
	}

	// Delete physical file
	if err := os.Remove(fileModel.FilePath); err != nil {
		// Log the error but don't fail the operation
		// The metadata is already deleted, so we consider this a partial success
		fmt.Printf("Warning: failed to delete physical file %s: %v\n", fileModel.FilePath, err)
	}

	return nil
}

// FileExists checks if a file exists by ID
func (fs *FileService) FileExists(id uuid.UUID) (bool, error) {
	return fs.fileRepo.Exists(id)
}

// validateFileSize checks if the file size is within limits
func (fs *FileService) validateFileSize(size int64) error {
	if size <= 0 {
		return errors.New("file size must be greater than 0")
	}
	if size > fs.maxFileSize {
		return fmt.Errorf("file size %d exceeds maximum allowed size of %d bytes", size, fs.maxFileSize)
	}
	return nil
}

// validateMimeType checks if the MIME type is allowed
func (fs *FileService) validateMimeType(mimeType string) error {
	if mimeType == "" {
		return errors.New("MIME type is required")
	}

	// Normalize MIME type
	mimeType = strings.ToLower(strings.TrimSpace(mimeType))

	// Check if MIME type is in allowed list
	for _, allowed := range fs.allowedTypes {
		if strings.ToLower(allowed) == mimeType {
			return nil
		}
	}

	return fmt.Errorf("file type %s is not allowed", mimeType)
}

// DetectMimeType attempts to detect MIME type from filename extension
func (fs *FileService) DetectMimeType(filename string) string {
	ext := filepath.Ext(filename)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		return "application/octet-stream" // Default binary type
	}
	return mimeType
}

// GetMaxFileSize returns the maximum allowed file size
func (fs *FileService) GetMaxFileSize() int64 {
	return fs.maxFileSize
}

// GetAllowedTypes returns the list of allowed MIME types
func (fs *FileService) GetAllowedTypes() []string {
	return fs.allowedTypes
}