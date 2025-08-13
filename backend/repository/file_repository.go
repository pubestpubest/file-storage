package repository

import (
	"file-storage-backend/models"

	"github.com/google/uuid"
)

// FileRepository defines the interface for file metadata operations
type FileRepository interface {
	Create(file *models.File) error
	GetByID(id uuid.UUID) (*models.File, error)
	GetAll() ([]models.File, error)
	Update(file *models.File) error
	Delete(id uuid.UUID) error
	Exists(id uuid.UUID) (bool, error)
}