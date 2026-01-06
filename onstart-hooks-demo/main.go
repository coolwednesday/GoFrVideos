package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"gofr.dev/pkg/gofr"
)

// In-memory cache to store frequently accessed data
type Cache struct {
	mu    sync.RWMutex
	items map[string]interface{}
}

func NewCache() *Cache {
	return &Cache{
		items: make(map[string]interface{}),
	}
}

func (c *Cache) Set(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = value
}

func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, exists := c.items[key]
	return value, exists
}

func (c *Cache) GetAll() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make(map[string]interface{})
	for k, v := range c.items {
		result[k] = v
	}
	return result
}

// CacheHandler holds dependencies for route handlers
type CacheHandler struct {
	cache *Cache
}

// NewCacheHandler creates a new handler with the given cache
func NewCacheHandler(cache *Cache) *CacheHandler {
	return &CacheHandler{cache: cache}
}

// GetAllCache returns all cached data
func (h *CacheHandler) GetAllCache(ctx *gofr.Context) (interface{}, error) {
	return h.cache.GetAll(), nil
}

// GetCacheByKey returns a specific cache entry by key
func (h *CacheHandler) GetCacheByKey(ctx *gofr.Context) (interface{}, error) {
	key := ctx.PathParam("key")

	value, exists := h.cache.Get(key)
	if !exists {
		return nil, fmt.Errorf("key '%s' not found in cache", key)
	}

	return map[string]interface{}{
		"key":   key,
		"value": value,
	}, nil
}

// GetSampleData returns the sample post from cache
func (h *CacheHandler) GetSampleData(ctx *gofr.Context) (interface{}, error) {
	samplePost, exists := h.cache.Get("sample_post")
	if !exists {
		return nil, fmt.Errorf("sample post not found in cache")
	}

	return samplePost, nil
}

// HealthCheck returns the health status of the application
func (h *CacheHandler) HealthCheck(ctx *gofr.Context) (interface{}, error) {
	return map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"cache":     h.cache != nil,
	}, nil
}

func main() {
	app := gofr.New()

	// Register external HTTP service for fetching data
	app.AddHTTPService("external-api", "https://jsonplaceholder.typicode.com")

	// Initialize the cache and handler outside of OnStart
	cache := NewCache()
	cacheHandler := NewCacheHandler(cache)

	// OnStart Hook: Populate in-memory cache with data from external API
	// This is the core use case, maintaining an in-memory cache
	// using GoFr's context to make API calls the GoFr way
	app.OnStart(func(ctx *gofr.Context) error {
		ctx.Logger.Info("Populating in-memory cache...")

		// Set application metadata
		cache.Set("app_name", "onstart-hooks-demo")
		cache.Set("startup_time", time.Now().Format(time.RFC3339))
		cache.Set("version", "1.0.0")

		// Fetch data from external API using GoFr's HTTP service
		// This demonstrates using ctx.GetHTTPService() to make API calls the GoFr way
		ctx.Logger.Info("Fetching data from external API to populate cache...")

		httpService := ctx.GetHTTPService("external-api")
		if httpService == nil {
			ctx.Logger.Warn("External API service not available, skipping cache population")
			return nil
		}

		// Make API call using GoFr's HTTP service
		resp, err := httpService.Get(ctx, "posts/1", nil)
		if err != nil {
			ctx.Logger.Warnf("Failed to fetch data from external API: %v", err)
			// Don't fail startup if external API is unavailable - graceful degradation
			return nil
		}
		defer resp.Body.Close()

		// Read response body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			ctx.Logger.Warnf("Failed to read response body: %v", err)
			return nil
		}

		// Parse JSON response
		var postData map[string]interface{}
		if err := json.Unmarshal(body, &postData); err != nil {
			ctx.Logger.Warnf("Failed to parse response: %v", err)
			return nil
		}

		// Store fetched data in in-memory cache
		cache.Set("sample_post", postData)
		ctx.Logger.Infof("Cache populated with data from external API: %v", postData["title"])

		return nil
	})

	// API Routes

	// Get all cached data
	app.GET("/cache", cacheHandler.GetAllCache)

	// Get specific cache key
	app.GET("/cache/{key}", cacheHandler.GetCacheByKey)

	// Example endpoint that uses the cached data
	app.GET("/sample-data", cacheHandler.GetSampleData)

	// Health check endpoint
	app.GET("/health", cacheHandler.HealthCheck)

	app.Run()
}
