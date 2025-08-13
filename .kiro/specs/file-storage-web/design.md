# Design Document

## Overview

The file storage web application is designed as a simple, containerized system that demonstrates basic file operations through a clean web interface. The architecture follows a microservices pattern with clear separation of concerns, optimized for easy Docker deployment and minimal complexity.

## Architecture

### System Architecture Diagram

```mermaid
graph TB
    User[User Browser] --> Nginx[Nginx Load Balancer]
    Nginx --> Frontend[React Frontend Container]
    Nginx --> Backend1[Go Backend Instance 1]
    Nginx --> Backend2[Go Backend Instance 2]
    
    Backend1 --> Redis[Redis Cache]
    Backend2 --> Redis
    Backend1 --> Postgres[PostgreSQL Database]
    Backend2 --> Postgres
    
    Backend1 --> FileStorage[Shared File Storage Volume]
    Backend2 --> FileStorage
```

### Container Architecture

- **Frontend Container**: Vite + React + TypeScript served by Nginx
- **Backend Containers**: Two identical Go + Gin + GORM instances
- **Load Balancer**: Nginx reverse proxy and static file server
- **Cache Layer**: Redis for metadata caching
- **Database**: PostgreSQL for persistent metadata storage
- **File Storage**: Docker volume shared between backend instances

## Components and Interfaces

### Frontend Component (React + TypeScript)

**Purpose**: Provides the user interface for file operations

**Key Components**:
- `FileUpload`: Handles file selection and upload with progress indication
- `FileList`: Displays uploaded files with metadata
- `FileActions`: Provides download and delete functionality
- `ErrorBoundary`: Handles and displays errors gracefully

**API Integration**:
- Uses Axios for HTTP requests to backend API
- Implements retry logic for failed requests
- Handles file upload progress and error states

### Backend Service (Go + Gin)

**Purpose**: Handles file operations and metadata management

**Key Endpoints**:
```
POST /api/files          - Upload file
GET  /api/files          - List files
GET  /api/files/:id      - Download file
DELETE /api/files/:id    - Delete file
GET  /health             - Health check
```

**Service Layers**:
- **Handler Layer**: HTTP request/response handling
- **Service Layer**: Business logic and file operations
- **Repository Layer**: Database operations using GORM
- **Cache Layer**: Redis integration for metadata caching

### Load Balancer (Nginx)

**Purpose**: Routes traffic and serves static files

**Configuration**:
- Serves React frontend static files
- Proxies API requests to backend instances using round-robin
- Handles CORS headers
- Provides basic request logging

### Caching Layer (Redis)

**Purpose**: Improves performance for metadata queries

**Usage**:
- Caches file metadata for quick retrieval
- TTL-based expiration (1 hour default)
- Cache-aside pattern implementation
- Simple key-value storage: `file:{id}` → metadata JSON

### Database (PostgreSQL)

**Purpose**: Persistent storage for file metadata

**Schema Design**: Single table approach for simplicity
```sql
CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    filename VARCHAR(255) NOT NULL,
    original_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    upload_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Data Models

### File Metadata Model

```typescript
interface FileMetadata {
  id: string;
  filename: string;
  originalName: string;
  fileSize: number;
  mimeType: string;
  filePath: string;
  uploadDate: string;
  createdAt: string;
  updatedAt: string;
}
```

### API Response Models

```typescript
interface UploadResponse {
  success: boolean;
  fileId: string;
  message: string;
}

interface FileListResponse {
  success: boolean;
  files: FileMetadata[];
  total: number;
}

interface ErrorResponse {
  success: false;
  error: string;
  message: string;
}
```

## Error Handling

### Frontend Error Handling
- Global error boundary for React component errors
- Axios interceptors for HTTP error handling
- User-friendly error messages for common scenarios
- Retry mechanism for network failures

### Backend Error Handling
- Structured error responses with consistent format
- Input validation with clear error messages
- File system error handling (disk space, permissions)
- Database connection error recovery
- Graceful degradation when Redis is unavailable

### Common Error Scenarios
- File too large (413 Payload Too Large)
- Unsupported file type (400 Bad Request)
- File not found (404 Not Found)
- Storage full (507 Insufficient Storage)
- Database connection issues (503 Service Unavailable)

## Testing Strategy

### Unit Testing
- **Frontend**: Jest + React Testing Library for component testing
- **Backend**: Go testing package for service and handler testing
- **Database**: Test database with migrations for repository testing

### Integration Testing
- **API Testing**: Test all endpoints with various file types and sizes
- **Database Integration**: Test GORM models and queries
- **Cache Integration**: Test Redis operations and fallback behavior

### Container Testing
- **Docker Compose**: Verify all services start and connect properly
- **Health Checks**: Ensure all containers report healthy status
- **Volume Mounting**: Verify file storage persistence across container restarts

### Manual Testing Scenarios
- Upload various file types and sizes
- Test concurrent uploads from multiple browser tabs
- Verify file persistence after container restarts
- Test load balancing by stopping one backend instance
- Verify cache behavior by monitoring Redis

## Deployment Configuration

### Docker Compose Structure
```yaml
services:
  frontend:     # React app built and served by Nginx
  backend-1:    # First Go backend instance
  backend-2:    # Second Go backend instance  
  nginx:        # Load balancer and reverse proxy
  redis:        # Cache layer
  postgres:     # Database
  
volumes:
  file-storage: # Shared file storage
  postgres-data: # Database persistence
```

### Environment Configuration
- Database connection strings
- Redis connection settings
- File upload size limits
- CORS origins configuration
- JWT secret for future authentication (placeholder)

### Health Checks
- All services include health check endpoints
- Docker Compose health checks ensure proper startup order
- Nginx upstream health monitoring

This design prioritizes simplicity while demonstrating key concepts of containerized microservices architecture, making it perfect for a prototype that can be easily deployed and understood.