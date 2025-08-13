package repository

import (
	"errors"
	"file-storage-backend/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PostgresFileRepository implements FileRepository using PostgreSQL
type PostgresFileRepository struct {
	db *gorm.DB
}

// NewPostgresFileRepository creates a new PostgreSQL file repository
func NewPostgresFileRepository(db *gorm.DB) FileRepository {
	return &PostgresFileRepository{
		db: db,
	}
}

// Create inserts a new file record into the database
func (r *PostgresFileRepository) Create(file *models.File) error {
	if file == nil {
		return errors.New("file cannot be nil")
	}

	result := r.db.Create(file)
	if result.Error != nil {
		return result.Error
	}

	return nil
}

// GetByID retrieves a file record by its ID
func (r *PostgresFileRepository) GetByID(id uuid.UUID) (*models.File, error) {
	var file models.File
	
	result := r.db.Where("id = ?", id).First(&file)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("file not found")
		}
		return nil, result.Error
	}

	return &file, nil
}

// GetAll retrieves all file records from the database
func (r *PostgresFileRepository) GetAll() ([]models.File, error) {
	var files []models.File
	
	result := r.db.Order("upload_date DESC").Find(&files)
	if result.Error != nil {
		return nil, result.Error
	}

	return files, nil
}

// Update modifies an existing file record
func (r *PostgresFileRepository) Update(file *models.File) error {
	if file == nil {
		return errors.New("file cannot be nil")
	}

	result := r.db.Save(file)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("file not found")
	}

	return nil
}

// Delete removes a file record from the database
func (r *PostgresFileRepository) Delete(id uuid.UUID) error {
	result := r.db.Delete(&models.File{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("file not found")
	}

	return nil
}

// Exists checks if a file record exists in the database
func (r *PostgresFileRepository) Exists(id uuid.UUID) (bool, error) {
	var count int64
	
	result := r.db.Model(&models.File{}).Where("id = ?", id).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}

	return count > 0, nil
}