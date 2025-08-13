package cache

import (
	"testing"
	"time"

	"file-storage-backend/models"

	"github.com/google/uuid"
)

// TestCacheService tests the basic cache operations
func TestCacheService(t *testing.T) {
	// Skip test if Redis is not available
	if !IsRedisAvailable() {
		t.Skip("Redis not available, skipping cache tests")
	}

	cs := NewCacheService()

	// Clear cache before testing
	if err := cs.ClearAll(); err != nil {
		t.Fatalf("Failed to clear cache: %v", err)
	}

	// Create a test file
	testFile := &models.File{
		ID:           uuid.New(),
		Filename:     "test-file.txt",
		OriginalName: "original-test-file.txt",
		FileSize:     1024,
		MimeType:     "text/plain",
		FilePath:     "/uploads/test-file.txt",
		UploadDate:   time.Now(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Test SetFile
	err := cs.SetFile(testFile)
	if err != nil {
		t.Fatalf("Failed to set file in cache: %v", err)
	}

	// Test GetFile
	cachedFile, err := cs.GetFile(testFile.ID)
	if err != nil {
		t.Fatalf("Failed to get file from cache: %v", err)
	}

	if cachedFile == nil {
		t.Fatal("Expected cached file, got nil")
	}

	if cachedFile.ID != testFile.ID {
		t.Errorf("Expected ID %s, got %s", testFile.ID, cachedFile.ID)
	}

	if cachedFile.Filename != testFile.Filename {
		t.Errorf("Expected filename %s, got %s", testFile.Filename, cachedFile.Filename)
	}

	// Test DeleteFile
	err = cs.DeleteFile(testFile.ID)
	if err != nil {
		t.Fatalf("Failed to delete file from cache: %v", err)
	}

	// Verify file is deleted
	deletedFile, err := cs.GetFile(testFile.ID)
	if err != nil {
		t.Fatalf("Error getting deleted file: %v", err)
	}

	if deletedFile != nil {
		t.Error("Expected nil after deletion, got file")
	}
}

// TestFileListCache tests the file list caching functionality
func TestFileListCache(t *testing.T) {
	// Skip test if Redis is not available
	if !IsRedisAvailable() {
		t.Skip("Redis not available, skipping cache tests")
	}

	cs := NewCacheService()

	// Clear cache before testing
	if err := cs.ClearAll(); err != nil {
		t.Fatalf("Failed to clear cache: %v", err)
	}

	// Create test files
	testFiles := []models.File{
		{
			ID:           uuid.New(),
			Filename:     "file1.txt",
			OriginalName: "file1.txt",
			FileSize:     100,
			MimeType:     "text/plain",
			FilePath:     "/uploads/file1.txt",
			UploadDate:   time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
		{
			ID:           uuid.New(),
			Filename:     "file2.txt",
			OriginalName: "file2.txt",
			FileSize:     200,
			MimeType:     "text/plain",
			FilePath:     "/uploads/file2.txt",
			UploadDate:   time.Now(),
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		},
	}

	// Test SetFileList
	err := cs.SetFileList(testFiles)
	if err != nil {
		t.Fatalf("Failed to set file list in cache: %v", err)
	}

	// Test GetFileList
	cachedFiles, err := cs.GetFileList()
	if err != nil {
		t.Fatalf("Failed to get file list from cache: %v", err)
	}

	if cachedFiles == nil {
		t.Fatal("Expected cached file list, got nil")
	}

	if len(cachedFiles) != len(testFiles) {
		t.Errorf("Expected %d files, got %d", len(testFiles), len(cachedFiles))
	}

	// Test InvalidateFileList
	err = cs.InvalidateFileList()
	if err != nil {
		t.Fatalf("Failed to invalidate file list: %v", err)
	}

	// Verify file list is invalidated
	invalidatedFiles, err := cs.GetFileList()
	if err != nil {
		t.Fatalf("Error getting invalidated file list: %v", err)
	}

	if invalidatedFiles != nil {
		t.Error("Expected nil after invalidation, got file list")
	}
}