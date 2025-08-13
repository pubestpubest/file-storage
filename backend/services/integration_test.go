package services

import (
	"os"
	"strings"
	"testing"
)

// TestFileServiceIntegration tests the file service with a real repository mock
func TestFileServiceIntegration(t *testing.T) {
	// Create temporary directory for testing
	tempDir, err := os.MkdirTemp("", "file_service_integration_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create file service with mock repository
	mockRepo := NewMockFileRepository()
	config := FileServiceConfig{
		StoragePath:  tempDir,
		MaxFileSize:  10 * 1024 * 1024, // 10MB
		AllowedTypes: []string{"text/plain", "image/jpeg", "application/pdf"},
	}
	
	var service FileServiceInterface = NewFileService(mockRepo, config)

	// Test complete workflow: upload -> list -> download -> delete
	t.Run("complete file workflow", func(t *testing.T) {
		// 1. Upload a file
		content := "This is a test file content for integration testing."
		reader := strings.NewReader(content)
		
		uploadedFile, err := service.UploadFile(reader, "integration_test.txt", int64(len(content)), "text/plain")
		if err != nil {
			t.Fatalf("Failed to upload file: %v", err)
		}

		// 2. Verify file exists
		exists, err := service.FileExists(uploadedFile.ID)
		if err != nil {
			t.Fatalf("Error checking file existence: %v", err)
		}
		if !exists {
			t.Error("File should exist after upload")
		}

		// 3. Get file metadata
		metadata, err := service.GetFile(uploadedFile.ID)
		if err != nil {
			t.Fatalf("Failed to get file metadata: %v", err)
		}
		if metadata.OriginalName != "integration_test.txt" {
			t.Errorf("Expected original name 'integration_test.txt', got: %s", metadata.OriginalName)
		}

		// 4. List all files
		allFiles, err := service.GetAllFiles()
		if err != nil {
			t.Fatalf("Failed to get all files: %v", err)
		}
		if len(allFiles) != 1 {
			t.Errorf("Expected 1 file, got: %d", len(allFiles))
		}

		// 5. Download the file
		file, downloadMetadata, err := service.DownloadFile(uploadedFile.ID)
		if err != nil {
			t.Fatalf("Failed to download file: %v", err)
		}
		defer file.Close()

		if downloadMetadata.ID != uploadedFile.ID {
			t.Errorf("Downloaded file ID mismatch")
		}

		// Read and verify content
		buf := make([]byte, len(content))
		n, err := file.Read(buf)
		if err != nil {
			t.Fatalf("Failed to read downloaded file: %v", err)
		}
		if string(buf[:n]) != content {
			t.Errorf("Downloaded content mismatch. Expected: %s, Got: %s", content, string(buf[:n]))
		}

		// 6. Delete the file
		err = service.DeleteFile(uploadedFile.ID)
		if err != nil {
			t.Fatalf("Failed to delete file: %v", err)
		}

		// 7. Verify file no longer exists
		exists, err = service.FileExists(uploadedFile.ID)
		if err != nil {
			t.Fatalf("Error checking file existence after deletion: %v", err)
		}
		if exists {
			t.Error("File should not exist after deletion")
		}

		// 8. Verify file list is empty
		allFiles, err = service.GetAllFiles()
		if err != nil {
			t.Fatalf("Failed to get all files after deletion: %v", err)
		}
		if len(allFiles) != 0 {
			t.Errorf("Expected 0 files after deletion, got: %d", len(allFiles))
		}
	})

	t.Run("service configuration", func(t *testing.T) {
		maxSize := service.GetMaxFileSize()
		if maxSize != 10*1024*1024 {
			t.Errorf("Expected max file size 10MB, got: %d", maxSize)
		}

		allowedTypes := service.GetAllowedTypes()
		expectedTypes := []string{"text/plain", "image/jpeg", "application/pdf"}
		if len(allowedTypes) != len(expectedTypes) {
			t.Errorf("Expected %d allowed types, got: %d", len(expectedTypes), len(allowedTypes))
		}

		// Test MIME type detection
		mimeType := service.DetectMimeType("test.txt")
		if !strings.HasPrefix(mimeType, "text/plain") {
			t.Errorf("Expected MIME type to start with 'text/plain', got: %s", mimeType)
		}
	})
}