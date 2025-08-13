package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// File represents the file metadata stored in the database
type File struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Filename     string    `json:"filename" gorm:"not null;size:255"`
	OriginalName string    `json:"originalName" gorm:"column:original_name;not null;size:255"`
	FileSize     int64     `json:"fileSize" gorm:"column:file_size;not null"`
	MimeType     string    `json:"mimeType" gorm:"column:mime_type;not null;size:100"`
	FilePath     string    `json:"filePath" gorm:"column:file_path;not null;size:500"`
	UploadDate   time.Time `json:"uploadDate" gorm:"column:upload_date;default:CURRENT_TIMESTAMP"`
	CreatedAt    time.Time `json:"createdAt" gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time `json:"updatedAt" gorm:"default:CURRENT_TIMESTAMP"`
}

// BeforeCreate will set a UUID rather than numeric ID
func (f *File) BeforeCreate(tx *gorm.DB) error {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	return nil
}

// TableName specifies the table name for the File model
func (File) TableName() string {
	return "files"
}