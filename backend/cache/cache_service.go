package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"file-storage-backend/models"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const (
	// DefaultTTL is the default time-to-live for cached items (1 hour)
	DefaultTTL = time.Hour
	// FileKeyPrefix is the prefix for file metadata cache keys
	FileKeyPrefix = "file:"
	// FileListKey is the key for the file list cache
	FileListKey = "files:all"
)

// CacheService provides caching operations for file metadata
type CacheService struct {
	client *redis.Client
	ctx    context.Context
}

// NewCacheService creates a new cache service instance
func NewCacheService() *CacheService {
	return &CacheService{
		client: RedisClient,
		ctx:    context.Background(),
	}
}

// GetFile retrieves a file from cache by ID
func (cs *CacheService) GetFile(id uuid.UUID) (*models.File, error) {
	if !IsRedisAvailable() {
		return nil, fmt.Errorf("redis not available")
	}

	key := FileKeyPrefix + id.String()
	val, err := cs.client.Get(cs.ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get file from cache: %v", err)
	}

	var file models.File
	if err := json.Unmarshal([]byte(val), &file); err != nil {
		log.Printf("Failed to unmarshal cached file %s: %v", id, err)
		// Delete corrupted cache entry
		cs.DeleteFile(id)
		return nil, fmt.Errorf("failed to unmarshal cached file: %v", err)
	}

	return &file, nil
}

// SetFile stores a file in cache
func (cs *CacheService) SetFile(file *models.File) error {
	if !IsRedisAvailable() {
		log.Println("Redis not available, skipping cache set")
		return nil // Graceful degradation
	}

	key := FileKeyPrefix + file.ID.String()
	data, err := json.Marshal(file)
	if err != nil {
		return fmt.Errorf("failed to marshal file for cache: %v", err)
	}

	err = cs.client.Set(cs.ctx, key, data, DefaultTTL).Err()
	if err != nil {
		log.Printf("Failed to cache file %s: %v", file.ID, err)
		return fmt.Errorf("failed to set file in cache: %v", err)
	}

	// Invalidate file list cache when a new file is added
	cs.InvalidateFileList()

	return nil
}

// DeleteFile removes a file from cache
func (cs *CacheService) DeleteFile(id uuid.UUID) error {
	if !IsRedisAvailable() {
		log.Println("Redis not available, skipping cache delete")
		return nil // Graceful degradation
	}

	key := FileKeyPrefix + id.String()
	err := cs.client.Del(cs.ctx, key).Err()
	if err != nil {
		log.Printf("Failed to delete cached file %s: %v", id, err)
		return fmt.Errorf("failed to delete file from cache: %v", err)
	}

	// Invalidate file list cache when a file is deleted
	cs.InvalidateFileList()

	return nil
}

// GetFileList retrieves the file list from cache
func (cs *CacheService) GetFileList() ([]models.File, error) {
	if !IsRedisAvailable() {
		return nil, fmt.Errorf("redis not available")
	}

	val, err := cs.client.Get(cs.ctx, FileListKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get file list from cache: %v", err)
	}

	var files []models.File
	if err := json.Unmarshal([]byte(val), &files); err != nil {
		log.Printf("Failed to unmarshal cached file list: %v", err)
		// Delete corrupted cache entry
		cs.InvalidateFileList()
		return nil, fmt.Errorf("failed to unmarshal cached file list: %v", err)
	}

	return files, nil
}

// SetFileList stores the file list in cache
func (cs *CacheService) SetFileList(files []models.File) error {
	if !IsRedisAvailable() {
		log.Println("Redis not available, skipping file list cache set")
		return nil // Graceful degradation
	}

	data, err := json.Marshal(files)
	if err != nil {
		return fmt.Errorf("failed to marshal file list for cache: %v", err)
	}

	err = cs.client.Set(cs.ctx, FileListKey, data, DefaultTTL).Err()
	if err != nil {
		log.Printf("Failed to cache file list: %v", err)
		return fmt.Errorf("failed to set file list in cache: %v", err)
	}

	return nil
}

// InvalidateFileList removes the file list from cache
func (cs *CacheService) InvalidateFileList() error {
	if !IsRedisAvailable() {
		return nil // Graceful degradation
	}

	err := cs.client.Del(cs.ctx, FileListKey).Err()
	if err != nil {
		log.Printf("Failed to invalidate file list cache: %v", err)
	}
	return err
}

// ClearAll removes all cached data (useful for testing)
func (cs *CacheService) ClearAll() error {
	if !IsRedisAvailable() {
		return fmt.Errorf("redis not available")
	}

	// Get all file keys
	keys, err := cs.client.Keys(cs.ctx, FileKeyPrefix+"*").Result()
	if err != nil {
		return fmt.Errorf("failed to get cache keys: %v", err)
	}

	// Add file list key
	keys = append(keys, FileListKey)

	if len(keys) > 0 {
		err = cs.client.Del(cs.ctx, keys...).Err()
		if err != nil {
			return fmt.Errorf("failed to clear cache: %v", err)
		}
	}

	return nil
}