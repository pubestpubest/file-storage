package repository

import (
	"log"

	"file-storage-backend/cache"
	"file-storage-backend/models"

	"github.com/google/uuid"
)

// CachedFileRepository implements the cache-aside pattern for file operations
type CachedFileRepository struct {
	repo         FileRepository
	cacheService *cache.CacheService
}

// NewCachedFileRepository creates a new cached file repository
func NewCachedFileRepository(repo FileRepository) *CachedFileRepository {
	return &CachedFileRepository{
		repo:         repo,
		cacheService: cache.NewCacheService(),
	}
}

// Create creates a new file and caches it
func (cr *CachedFileRepository) Create(file *models.File) error {
	// Create in database first
	err := cr.repo.Create(file)
	if err != nil {
		return err
	}

	// Cache the created file
	if cacheErr := cr.cacheService.SetFile(file); cacheErr != nil {
		log.Printf("Failed to cache created file %s: %v", file.ID, cacheErr)
		// Don't return error - cache failure shouldn't fail the operation
	}

	return nil
}

// GetByID retrieves a file by ID using cache-aside pattern
func (cr *CachedFileRepository) GetByID(id uuid.UUID) (*models.File, error) {
	// Try to get from cache first
	cachedFile, err := cr.cacheService.GetFile(id)
	if err != nil {
		log.Printf("Cache error for file %s: %v", id, err)
		// Continue to database on cache error
	} else if cachedFile != nil {
		// Cache hit
		return cachedFile, nil
	}

	// Cache miss - get from database
	file, err := cr.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if file != nil {
		// Cache the retrieved file
		if cacheErr := cr.cacheService.SetFile(file); cacheErr != nil {
			log.Printf("Failed to cache retrieved file %s: %v", file.ID, cacheErr)
			// Don't return error - cache failure shouldn't fail the operation
		}
	}

	return file, nil
}

// GetAll retrieves all files using cache-aside pattern
func (cr *CachedFileRepository) GetAll() ([]models.File, error) {
	// Try to get from cache first
	cachedFiles, err := cr.cacheService.GetFileList()
	if err != nil {
		log.Printf("Cache error for file list: %v", err)
		// Continue to database on cache error
	} else if cachedFiles != nil {
		// Cache hit
		return cachedFiles, nil
	}

	// Cache miss - get from database
	files, err := cr.repo.GetAll()
	if err != nil {
		return nil, err
	}

	// Cache the retrieved file list
	if cacheErr := cr.cacheService.SetFileList(files); cacheErr != nil {
		log.Printf("Failed to cache file list: %v", cacheErr)
		// Don't return error - cache failure shouldn't fail the operation
	}

	return files, nil
}

// Update updates a file and invalidates cache
func (cr *CachedFileRepository) Update(file *models.File) error {
	// Update in database first
	err := cr.repo.Update(file)
	if err != nil {
		return err
	}

	// Update cache with new data
	if cacheErr := cr.cacheService.SetFile(file); cacheErr != nil {
		log.Printf("Failed to update cached file %s: %v", file.ID, cacheErr)
		// Don't return error - cache failure shouldn't fail the operation
	}

	return nil
}

// Delete deletes a file and removes it from cache
func (cr *CachedFileRepository) Delete(id uuid.UUID) error {
	// Delete from database first
	err := cr.repo.Delete(id)
	if err != nil {
		return err
	}

	// Remove from cache
	if cacheErr := cr.cacheService.DeleteFile(id); cacheErr != nil {
		log.Printf("Failed to delete cached file %s: %v", id, cacheErr)
		// Don't return error - cache failure shouldn't fail the operation
	}

	return nil
}

// Exists checks if a file exists, using cache when possible
func (cr *CachedFileRepository) Exists(id uuid.UUID) (bool, error) {
	// Try cache first
	cachedFile, err := cr.cacheService.GetFile(id)
	if err != nil {
		log.Printf("Cache error checking existence for file %s: %v", id, err)
		// Continue to database on cache error
	} else if cachedFile != nil {
		// Cache hit - file exists
		return true, nil
	}

	// Cache miss or error - check database
	return cr.repo.Exists(id)
}