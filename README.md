# File Storage Web Application

A simple containerized file storage system with a web interface, demonstrating microservices architecture with Docker Compose.

## Architecture

- **Frontend**: React + TypeScript + Vite
- **Backend**: Go + Gin + GORM (2 instances for load balancing)
- **Load Balancer**: Nginx reverse proxy
- **Database**: PostgreSQL
- **Cache**: Redis
- **File Storage**: Shared Docker volume

## Quick Start

1. Clone the repository
2. Copy environment variables:
   ```bash
   cp .env.example .env
   ```
3. Start all services:
   ```bash
   docker-compose up --build
   ```
4. Access the application at http://localhost

## Services

- **Web Interface**: http://localhost
- **API**: http://localhost/api
- **Health Check**: http://localhost/health

## Environment Variables

See `.env.example` for all available configuration options.

## Development

Each service has its own Dockerfile and can be developed independently:

- `frontend/` - React frontend application
- `backend/` - Go backend service
- `nginx/` - Load balancer configuration

## File Upload Limits

Default maximum file size: 10MB (configurable via `MAX_FILE_SIZE` environment variable)

## Health Checks

All services include health checks for monitoring and proper startup ordering.