# OnStart Hooks Demo - In-Memory Cache with External API

A demonstration of GoFr's `OnStart` hook feature showcasing how to initialize and populate an in-memory cache using GoFr's context to make API calls the GoFr way.

## Overview

This project demonstrates the core use case from the [GoFr OnStart proposal](https://github.com/gofr-dev/gofr/issues/1848): **maintaining an in-memory cache using GoFr's context to make API calls the GoFr way**.

### The Problem

Sometimes applications need to maintain an in-memory cache, but there was no method to do this using GoFr's container or context. While you could manually initialize `NewHTTPService()` or database connections before `app.Run()`, this approach:
- Bypasses GoFr's dependency injection and lifecycle management
- Introduces duplicate config handling
- Makes the codebase inconsistent with other GoFr-based services

### The Solution

GoFr's `OnStart` hook provides access to a fully initialized `*gofr.Context` that includes:
- `ctx.GetHTTPService()` - Access to registered HTTP services
- `ctx.Logger` - Structured logging
- `ctx.Config` - Configuration access
- All other GoFr-managed services

This allows you to initialize your in-memory cache and populate it with data from external APIs using GoFr's dependency injection system.

## Features

- ✅ **In-Memory Cache**: Thread-safe cache implementation
- ✅ **External API Integration**: Fetch data using GoFr's HTTP service
- ✅ **GoFr Way**: Uses `ctx.GetHTTPService()` for API calls
- ✅ **Graceful Degradation**: App starts even if external API is unavailable
- ✅ **Dependency Injection**: Full access to GoFr's context and services

## Prerequisites

- Go 1.25 or higher
- No external dependencies required (uses public API for demo)

## Quick Start

1. Navigate to the project directory:
```bash
cd examples/onstart-hooks-demo
```

2. Install dependencies:
```bash
go mod download
```

3. Run the application:
```bash
go run main.go
```

The application will:
1. Initialize the in-memory cache
2. Fetch data from an external API using GoFr's HTTP service
3. Populate the cache with the fetched data
4. Start the HTTP server

## API Endpoints

### Get All Cache Data
```bash
GET /cache
```

Returns all data stored in the in-memory cache.

**Response:**
```json
{
  "app_name": "onstart-hooks-demo",
  "startup_time": "2025-01-21T10:00:00Z",
  "version": "1.0.0",
  "sample_post": {
    "userId": 1,
    "id": 1,
    "title": "...",
    "body": "..."
  }
}
```

### Get Specific Cache Key
```bash
GET /cache/{key}
```

Returns the value for a specific cache key.

**Example:**
```bash
curl http://localhost:8000/cache/app_name
```

**Response:**
```json
{
  "key": "app_name",
  "value": "onstart-hooks-demo"
}
```

### Get Sample Data
```bash
GET /sample-data
```

Returns the sample data fetched from external API during cache initialization.

### Health Check
```bash
GET /health
```

Returns the health status of the application.

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2025-01-21T10:00:00Z",
  "cache": true
}
```

## How It Works

### OnStart Hook

The `OnStart` hook runs before the HTTP server starts, ensuring the cache is initialized and populated before accepting requests:

```go
app.OnStart(func(ctx *gofr.Context) error {
    ctx.Logger.Info("Initializing in-memory cache...")
    
    // Initialize the cache
    appCache = NewCache()
    
    // Set application metadata
    appCache.Set("app_name", ctx.Config.GetOrDefault("APP_NAME", "demo"))
    appCache.Set("startup_time", time.Now().Format(time.RFC3339))
    
    // Fetch data from external API using GoFr's HTTP service
    httpService := ctx.GetHTTPService("external-api")
    resp, err := httpService.Get(ctx, "posts/1", nil)
    // ... handle response and store in cache
    
    return nil
})
```

### Key Points

1. **GoFr Context Access**: The hook receives a fully initialized `*gofr.Context` with access to all GoFr services
2. **HTTP Service**: Uses `ctx.GetHTTPService()` to access registered HTTP services - this is the GoFr way
3. **Dependency Injection**: All services are managed by GoFr's container
4. **Graceful Degradation**: If the external API is unavailable, the app still starts (logs a warning)
5. **Fail-Fast**: If the hook returns an error, the application won't start

## Why OnStart vs main()?

You might wonder: why not just initialize the cache in `main()` before `app.Run()`?

The key difference is that `OnStart` gives you access to the fully initialized GoFr context. This means:
- You can use `ctx.GetHTTPService()` to make API calls the GoFr way
- You have access to `ctx.Logger` for structured logging
- You can use `ctx.Config` for configuration
- All services are dependency-injected and managed by GoFr

In `main()`, these aren't available yet because GoFr hasn't initialized them.

## Other Use Cases

While this demo focuses on in-memory cache initialization, OnStart hooks can also be used for:

- **Pre-flight Checks**: Verify dependencies (Redis, Database, external services) before serving traffic
- **Cache Warming**: Pre-populate Redis or other caches with frequently accessed data
- **Database Seeding**: Seed initial data in development/staging environments
- **Worker Pool Initialization**: Start background workers before accepting requests
- **Configuration Loading**: Fetch and validate configuration from external sources
- **Connection Validation**: Test all datasource connections before startup

See the [GoFr documentation](https://gofr.dev/docs/advanced-guide/startup-hooks) for more examples.

## Production Considerations

- **Error Handling**: Distinguish between critical and non-critical initialization
- **Timeout**: External API calls should have timeouts to prevent hanging
- **Retries**: Consider retry logic for transient failures
- **Monitoring**: Log all initialization steps for observability
- **Testing**: Test OnStart hooks in your test suite

## Troubleshooting

### Cache Not Populated
- Check logs for API call errors
- Verify external API is accessible
- Check network connectivity

### Application Won't Start
- Check logs for OnStart hook errors
- Verify all required dependencies are available
- Ensure external API is reachable (if critical)

## References

- [GoFr Documentation](https://gofr.dev)
- [GoFr OnStart Hook Guide](https://gofr.dev/docs/advanced-guide/startup-hooks)
- [GoFr HTTP Service Guide](https://gofr.dev/docs/advanced-guide/http-communication)
- [Original Proposal Issue](https://github.com/gofr-dev/gofr/issues/1848)
