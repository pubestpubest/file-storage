package services

import (
	"errors"
	"file-storage-backend/models"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// MockFileRepository implements FileRepository for testing
type MockFileRepository struct {
	files map[uuid.UUID]*models.File
}

func NewMockFileRepository() *MockFileRepository {
	return &MockFileRepository{
		files: make(map[uuid.UUID]*models.File),
	}
}

func (m *MockFileRepository) Create(file *models.File) error {
	m.files[file.ID] = file
	return nil
}

func (m *MockFileRepository) GetByID(id uuid.UUID) (*models.File, error) {
	file, exists := m.files[id]
	if !exists {
		return nil, errors.New("file not found")
	}
	return file, nil
}

func (m *MockFileRepository) GetAll() ([]models.File, error) {
	files := make([]models.File, 0, len(m.files))
	for _, file := range m.files {
		files = append(files, *file)
	}
	return files, nil
}

func (m *MockFileRepository) Update(file *models.File) error {
	m.files[file.ID] = file
	return nil
}

func (m *MockFileRepository) Delete(id uuid.UUID) error {
	delete(m.files, id)
	return nil
}

func (m *MockFileRepository) Exists(id uuid.UUID) (bool, error) {
	_, exists := m.files[id]
	return exists, nil
}

func TestFileService_UploadFile(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "file_service_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create file service
	mockRepo := NewMockFileRepository()
	config := FileServiceConfig{
		StoragePath:  tempDir,
		MaxFileSize:  1024, // 1KB for testing
		AllowedTypes: []string{"text/plain", "image/jpeg"},
	}
	service := NewFileService(mockRepo, config)

	t.Run("successful upload", func(t *testing.T) {
		content := "Hello, World!"
		reader := strings.NewReader(content)
		
		file, err := service.UploadFile(reader, "test.txt", int64(len(content)), "text/plain")
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		if file.OriginalName != "test.txt" {
			t.Errorf("Expected original name 'test.txt', got: %s", file.OriginalName)
		}

		if file.FileSize != int64(len(content)) {
			t.Errorf("Expected file size %d, got: %d", len(content), file.FileSize)
		}

		// Check if file exists on disk
		if _, err := os.Stat(file.FilePath); os.IsNotExist(err) {
			t.Error("File was not created on disk")
		}
	})

	t.Run("file too large", func(t *testing.T) {
		content := strings.Repeat("a", 2048) // 2KB, exceeds 1KB limit
		reader := strings.NewReader(content)
		
		_, err := service.UploadFile(reader, "large.txt", int64(len(content)), "text/plain")
		if err == nil {
			t.Error("Expected error for file too large, got nil")
		}
	})

	t.Run("invalid mime type", func(t *testing.T) {
		content := "Hello, World!"
		reader := strings.NewReader(content)
		
		_, err := service.UploadFile(reader, "test.exe", int64(len(content)), "application/x-executable")
		if err == nil {
			t.Error("Expected error for invalid mime type, got nil")
		}
	})
}

func TestFileService_DownloadFile(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "file_service_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create file service
	mockRepo := NewMockFileRepository()
	config := FileServiceConfig{
		StoragePath:  tempDir,
		MaxFileSize:  1024,
		AllowedTypes: []string{"text/plain"},
	}
	service := NewFileService(mockRepo, config)

	t.Run("successful download", func(t *testing.T) {
		// First upload a file
		content := "Hello, World!"
		reader := strings.NewReader(content)
		
		uploadedFile, err := service.UploadFile(reader, "test.txt", int64(len(content)), "text/plain")
		if err != nil {
			t.Fatalf("Failed to upload file: %v", err)
		}

		// Now download it
		file, metadata, err := service.DownloadFile(uploadedFile.ID)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		defer file.Close()

		if metadata.ID != uploadedFile.ID {
			t.Errorf("Expected file ID %s, got: %s", uploadedFile.ID, metadata.ID)
		}

		// Read content and verify
		buf := make([]byte, len(content))
		n, err := file.Read(buf)
		if err != nil {
			t.Fatalf("Failed to read file: %v", err)
		}

		if string(buf[:n]) != content {
			t.Errorf("Expected content '%s', got: '%s'", content, string(buf[:n]))
		}
	})

	t.Run("file not found", func(t *testing.T) {
		nonExistentID := uuid.New()
		_, _, err := service.DownloadFile(nonExistentID)
		if err == nil {
			t.Error("Expected error for non-existent file, got nil")
		}
	})
}

func TestFileService_DeleteFile(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "file_service_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create file service
	mockRepo := NewMockFileRepository()
	config := FileServiceConfig{
		StoragePath:  tempDir,
		MaxFileSize:  1024,
		AllowedTypes: []string{"text/plain"},
	}
	service := NewFileService(mockRepo, config)

	t.Run("successful deletion", func(t *testing.T) {
		// First upload a file
		content := "Hello, World!"
		reader := strings.NewReader(content)
		
		uploadedFile, err := service.UploadFile(reader, "test.txt", int64(len(content)), "text/plain")
		if err != nil {
			t.Fatalf("Failed to upload file: %v", err)
		}

		// Verify file exists on disk
		if _, err := os.Stat(uploadedFile.FilePath); os.IsNotExist(err) {
			t.Fatal("File should exist on disk before deletion")
		}

		// Delete the file
		err = service.DeleteFile(uploadedFile.ID)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}

		// Verify file is deleted from disk
		if _, err := os.Stat(uploadedFile.FilePath); !os.IsNotExist(err) {
			t.Error("File should be deleted from disk")
		}

		// Verify file is deleted from repository
		exists, err := service.FileExists(uploadedFile.ID)
		if err != nil {
			t.Fatalf("Error checking file existence: %v", err)
		}
		if exists {
			t.Error("File should not exist in repository after deletion")
		}
	})
}

func TestFileService_ValidateMimeType(t *testing.T) {
	mockRepo := NewMockFileRepository()
	config := FileServiceConfig{
		AllowedTypes: []string{"text/plain", "image/jpeg"},
	}
	service := NewFileService(mockRepo, config)

	tests := []struct {
		mimeType    string
		shouldError bool
	}{
		{"text/plain", false},
		{"image/jpeg", false},
		{"TEXT/PLAIN", false}, // Case insensitive
		{"application/pdf", true},
		{"", true},
	}

	for _, test := range tests {
		err := service.validateMimeType(test.mimeType)
		if test.shouldError && err == nil {
			t.Errorf("Expected error for mime type '%s', got nil", test.mimeType)
		}
		if !test.shouldError && err != nil {
			t.Errorf("Expected no error for mime type '%s', got: %v", test.mimeType, err)
		}
	}
}

func TestFileService_DetectMimeType(t *testing.T) {
	mockRepo := NewMockFileRepository()
	service := NewFileService(mockRepo, FileServiceConfig{})

	tests := []struct {
		filename     string
		expectedMime string
	}{
		{"test.txt", "text/plain; charset=utf-8"},
		{"image.jpg", "image/jpeg"},
		{"document.pdf", "application/pdf"},
		{"unknown.xyz", "application/octet-stream"},
	}

	for _, test := range tests {
		result := service.DetectMimeType(test.filename)
		if !strings.HasPrefix(result, strings.Split(test.expectedMime, ";")[0]) {
			t.Errorf("Expected mime type to start with '%s' for file '%s', got: '%s'", 
				strings.Split(test.expectedMime, ";")[0], test.filename, result)
		}
	}
}