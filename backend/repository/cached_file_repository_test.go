package repository

import (
	"testing"
	"time"

	"file-storage-backend/cache"
	"file-storage-backend/models"

	"github.com/google/uuid"
)

// MockFileRepository is a simple mock implementation for testing
type MockFileRepository struct {
	files map[uuid.UUID]*models.File
}

func NewMockFileRepository() *MockFileRepository {
	return &MockFileRepository{
		files: make(map[uuid.UUID]*models.File),
	}
}

func (m *MockFileRepository) Create(file *models.File) error {
	if file.ID == uuid.Nil {
		file.ID = uuid.New()
	}
	m.files[file.ID] = file
	return nil
}

func (m *MockFileRepository) GetByID(id uuid.UUID) (*models.File, error) {
	file, exists := m.files[id]
	if !exists {
		return nil, nil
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

// TestCachedFileRepository tests the cache-aside pattern implementation
func TestCachedFileRepository(t *testing.T) {
	// Skip test if Redis is not available
	if !cache.IsRedisAvailable() {
		t.Skip("Redis not available, skipping cached repository tests")
	}

	// Clear cache before testing
	cs := cache.NewCacheService()
	if err := cs.ClearAll(); err != nil {
		t.Fatalf("Failed to clear cache: %v", err)
	}

	// Create mock repository and cached repository
	mockRepo := NewMockFileRepository()
	cachedRepo := NewCachedFileRepository(mockRepo)

	// Create a test file
	testFile := &models.File{
		ID:           uuid.New(),
		Filename:     "cached-test-file.txt",
		OriginalName: "original-cached-test-file.txt",
		FileSize:     2048,
		MimeType:     "text/plain",
		FilePath:     "/uploads/cached-test-file.txt",
		UploadDate:   time.Now(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Test Create (should cache the file)
	err := cachedRepo.Create(testFile)
	if err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}

	// Test GetByID (should hit cache)
	retrievedFile, err := cachedRepo.GetByID(testFile.ID)
	if err != nil {
		t.Fatalf("Failed to get file: %v", err)
	}

	if retrievedFile == nil {
		t.Fatal("Expected file, got nil")
	}

	if retrievedFile.ID != testFile.ID {
		t.Errorf("Expected ID %s, got %s", testFile.ID, retrievedFile.ID)
	}

	// Test GetAll (should cache the file list)
	files, err := cachedRepo.GetAll()
	if err != nil {
		t.Fatalf("Failed to get all files: %v", err)
	}

	if len(files) != 1 {
		t.Errorf("Expected 1 file, got %d", len(files))
	}

	// Test Update (should update cache)
	testFile.Filename = "updated-cached-test-file.txt"
	err = cachedRepo.Update(testFile)
	if err != nil {
		t.Fatalf("Failed to update file: %v", err)
	}

	// Verify update in cache
	updatedFile, err := cachedRepo.GetByID(testFile.ID)
	if err != nil {
		t.Fatalf("Failed to get updated file: %v", err)
	}

	if updatedFile.Filename != "updated-cached-test-file.txt" {
		t.Errorf("Expected updated filename, got %s", updatedFile.Filename)
	}

	// Test Delete (should remove from cache)
	err = cachedRepo.Delete(testFile.ID)
	if err != nil {
		t.Fatalf("Failed to delete file: %v", err)
	}

	// Verify deletion
	exists, err := cachedRepo.Exists(testFile.ID)
	if err != nil {
		t.Fatalf("Failed to check file existence: %v", err)
	}

	if exists {
		t.Error("Expected file to not exist after deletion")
	}
}