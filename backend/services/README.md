# File Services

This package provides core file operations for the file storage backend.

## FileService

The `FileService` handles all file operations including upload, download, deletion, and validation.

### Features

- **File Upload**: Stores files to a shared volume with metadata tracking
- **File Download**: Serves files with proper headers and streaming
- **File Deletion**: Removes both metadata and physical files
- **File Validation**: Size limits and MIME type checking
- **MIME Type Detection**: Automatic detection from file extensions

### Configuration

```go
config := FileServiceConfig{
    StoragePath:  "/app/storage",           // Directory to store files
    MaxFileSize:  100 * 1024 * 1024,       // 100MB max file size
    AllowedTypes: []string{                 // Allowed MIME types
        "image/jpeg", "image/png", 
        "application/pdf", "text/plain",
    },
}

service := NewFileService(fileRepository, config)
```

### Usage Example

```go
// Upload a file
file, err := service.UploadFile(reader, "document.pdf", fileSize, "application/pdf")
if err != nil {
    // Handle error
}

// Download a file
fileHandle, metadata, err := service.DownloadFile(file.ID)
if err != nil {
    // Handle error
}
defer fileHandle.Close()

// Delete a file
err = service.DeleteFile(file.ID)
if err != nil {
    // Handle error
}
```

### Default Configuration

- **Storage Path**: `/app/storage`
- **Max File Size**: 100MB
- **Allowed Types**: Common file types (images, PDFs, text, documents, archives)

### Error Handling

The service provides detailed error messages for:
- File size validation
- MIME type validation
- Storage operations
- Database operations

### Testing

Run tests with:
```bash
go test ./services -v
```

The package includes comprehensive unit tests and integration tests covering all functionality.