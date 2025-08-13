# Redis Cache Layer

This package implements a Redis-based caching layer for the file storage backend using the cache-aside pattern.

## Components

### Redis Client (`redis_client.go`)
- Manages Redis connection and configuration
- Handles connection initialization and cleanup
- Provides availability checking for graceful degradation

### Cache Service (`cache_service.go`)
- Implements core caching operations (get, set, delete)
- Provides file metadata caching with TTL (1 hour default)
- Supports file list caching for improved performance
- Handles cache invalidation when files are modified
- Gracefully degrades when Redis is unavailable

### Cached Repository (`cached_file_repository.go`)
- Implements the cache-aside pattern
- Wraps the existing PostgreSQL repository
- Automatically caches retrieved data
- Invalidates cache on updates and deletes
- Falls back to database when cache is unavailable

## Configuration

Redis connection is configured via environment variables:

```bash
REDIS_HOST=redis          # Redis server hostname
REDIS_PORT=6379          # Redis server port
REDIS_PASSWORD=          # Redis password (optional)
REDIS_DB=0              # Redis database number
```

## Cache Keys

- Individual files: `file:{uuid}`
- File list: `files:all`

## Cache Behavior

1. **Cache Miss**: Data is retrieved from database and cached
2. **Cache Hit**: Data is returned directly from cache
3. **Cache Invalidation**: Cache is updated/deleted when data changes
4. **Graceful Degradation**: Operations continue normally if Redis is unavailable

## TTL (Time To Live)

- Default TTL: 1 hour
- Configurable per operation
- Automatic expiration prevents stale data

## Testing

Run tests with:
```bash
go test ./cache -v
```

Tests automatically skip if Redis is not available.