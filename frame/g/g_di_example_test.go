// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package g_test

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/gogf/gf/v2/frame/g"
)

// Example interfaces and implementations for demonstration

// AppConfig represents application configuration
type AppConfig struct {
	DatabaseURL string
	RedisURL    string
	APIKey      string
	Debug       bool
}

// DatabaseService interface
type DatabaseService interface {
	Query(sql string) ([]map[string]interface{}, error)
	HealthCheck() error
	Shutdown() error
}

// PostgresService implements DatabaseService
type PostgresService struct {
	db  *sql.DB
	url string
}

func (p *PostgresService) Query(sqlQuery string) ([]map[string]interface{}, error) {
	// Mock implementation
	return []map[string]interface{}{
		{"id": 1, "name": "John", "email": "john@example.com"},
	}, nil
}

func (p *PostgresService) HealthCheck() error {
	// Mock health check
	return nil
}

func (p *PostgresService) Shutdown() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// CacheService interface
type CacheService interface {
	Get(key string) (interface{}, error)
	Set(key string, value interface{}) error
	HealthCheck() error
}

// RedisService implements CacheService
type RedisService struct {
	url string
}

func (r *RedisService) Get(key string) (interface{}, error) {
	// Mock implementation
	return fmt.Sprintf("cached_value_for_%s", key), nil
}

func (r *RedisService) Set(key string, value interface{}) error {
	// Mock implementation
	return nil
}

func (r *RedisService) HealthCheck() error {
	// Mock health check
	return nil
}

// UserService depends on both database and cache
type UserService struct {
	db    DatabaseService
	cache CacheService
}

func (u *UserService) GetUser(id int) (map[string]interface{}, error) {
	// Try cache first
	cacheKey := fmt.Sprintf("user_%d", id)
	if cached, err := u.cache.Get(cacheKey); err == nil {
		return map[string]interface{}{
			"id":     id,
			"source": "cache",
			"data":   cached,
		}, nil
	}

	// Fallback to database
	users, err := u.db.Query(fmt.Sprintf("SELECT * FROM users WHERE id = %d", id))
	if err != nil {
		return nil, err
	}

	if len(users) > 0 {
		// Cache the result
		u.cache.Set(cacheKey, users[0])
		return users[0], nil
	}

	return nil, fmt.Errorf("user not found")
}

// Example_basicUsage demonstrates basic dependency injection usage
func Example_basicUsage() {
	// 1. Register configuration as a value
	config := AppConfig{
		DatabaseURL: "postgres://localhost:5432/myapp",
		RedisURL:    "redis://localhost:6379",
		APIKey:      "secret-api-key",
		Debug:       true,
	}
	g.ProvideValue(config)

	// 2. Register database service
	g.Provide(func() (DatabaseService, error) {
		cfg := g.MustInvoke[AppConfig]()
		// In real implementation, you would create actual database connection
		return &PostgresService{url: cfg.DatabaseURL}, nil
	})

	// 3. Register cache service
	g.Provide(func() (CacheService, error) {
		cfg := g.MustInvoke[AppConfig]()
		return &RedisService{url: cfg.RedisURL}, nil
	})

	// 4. Register user service that depends on both database and cache
	g.ProvideDeps(func(c *g.Container) (*UserService, error) {
		db := g.ContainerMustInvoke[DatabaseService](c)
		cache := g.ContainerMustInvoke[CacheService](c)
		return &UserService{db: db, cache: cache}, nil
	})

	// 5. Use the services
	userService := g.MustInvoke[*UserService]()
	user, err := userService.GetUser(123)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("User: %+v\n", user)

	// 6. Health check all services
	statuses := g.HealthCheck()
	for serviceName, err := range statuses {
		if err != nil {
			fmt.Printf("Service %s is unhealthy: %v\n", serviceName, err)
		} else {
			fmt.Printf("Service %s is healthy\n", serviceName)
		}
	}

	// 7. Graceful shutdown
	shutdownErrors := g.Shutdown()
	if shutdownErrors != nil && len(*shutdownErrors) > 0 {
		log.Printf("Errors during shutdown: %v", shutdownErrors)
	}

	// Output:
	// User: map[email:john@example.com id:1 name:John]
}

// Example_namedServices demonstrates using named services for multiple instances
func Example_namedServices() {
	// Register multiple database connections
	g.ProvideNamed("primary", func() (DatabaseService, error) {
		return &PostgresService{url: "postgres://primary-db:5432/app"}, nil
	})

	g.ProvideNamed("analytics", func() (DatabaseService, error) {
		return &PostgresService{url: "postgres://analytics-db:5432/analytics"}, nil
	})

	// Register environment-specific configurations
	g.ProvideNamedValue("env", "production")
	g.ProvideNamedValue("version", "1.2.3")

	// Use named services
	primaryDB := g.MustInvokeNamed[DatabaseService]("primary")
	analyticsDB := g.MustInvokeNamed[DatabaseService]("analytics")

	env := g.MustInvokeNamed[string]("env")
	version := g.MustInvokeNamed[string]("version")

	fmt.Printf("Environment: %s, Version: %s\n", env, version)

	// Use different databases for different purposes
	users, _ := primaryDB.Query("SELECT * FROM users")
	events, _ := analyticsDB.Query("SELECT * FROM events")

	fmt.Printf("Users: %d, Events: %d\n", len(users), len(events))

	// Output:
	// Environment: production, Version: 1.2.3
	// Users: 1, Events: 1
}

// Example_testing demonstrates how to use dependency injection for testing
func Example_testing() {
	// Original service registration
	g.Provide(func() (DatabaseService, error) {
		return &PostgresService{url: "postgres://localhost:5432/prod"}, nil
	})

	// For testing, clone the container and override with mocks
	testContainer := g.Clone()
	defer testContainer.Shutdown()

	// Override with mock database for testing
	g.ContainerOverride[DatabaseService](testContainer, func() (DatabaseService, error) {
		return &MockDatabaseService{}, nil
	})

	// Register user service in test container
	g.ContainerProvideDeps[*UserService](testContainer, func(c *g.Container) (*UserService, error) {
		db := g.ContainerMustInvoke[DatabaseService](c)
		cache := &MockCacheService{} // Mock cache
		return &UserService{db: db, cache: cache}, nil
	})

	// Test with mocked dependencies
	userService := g.ContainerMustInvoke[*UserService](testContainer)
	user, err := userService.GetUser(123)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Test user: %+v\n", user)

	// The main injector still has the original services
	mainUserService := g.MustInvoke[*UserService]()
	fmt.Printf("Main service type: %T\n", mainUserService)

	// Output:
	// Test user: map[data:mock_data_for_user_123 id:123 source:cache]
	// Main service type: *g_test.UserService
}

// Mock implementations for testing
type MockDatabaseService struct{}

func (m *MockDatabaseService) Query(sql string) ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{"id": 123, "name": "Mock User", "email": "mock@example.com"},
	}, nil
}

func (m *MockDatabaseService) HealthCheck() error { return nil }
func (m *MockDatabaseService) Shutdown() error    { return nil }

type MockCacheService struct{}

func (m *MockCacheService) Get(key string) (interface{}, error) {
	return fmt.Sprintf("mock_data_for_%s", key), nil
}

func (m *MockCacheService) Set(key string, value interface{}) error { return nil }
func (m *MockCacheService) HealthCheck() error                      { return nil }

// Example_lifecycleManagement demonstrates service lifecycle management
func Example_lifecycleManagement() {
	// Register services with lifecycle methods
	g.Provide(func() (DatabaseService, error) {
		fmt.Println("Initializing database service...")
		return &PostgresService{url: "postgres://localhost:5432/app"}, nil
	})

	g.Provide(func() (CacheService, error) {
		fmt.Println("Initializing cache service...")
		return &RedisService{url: "redis://localhost:6379"}, nil
	})

	// Services are created lazily when first requested
	fmt.Println("Services registered, but not yet created")

	// First invocation triggers creation
	db := g.MustInvoke[DatabaseService]()
	fmt.Printf("Database service created: %T\n", db)

	cache := g.MustInvoke[CacheService]()
	fmt.Printf("Cache service created: %T\n", cache)

	// Check which services are provided vs invoked
	provided := g.ListProvidedServices()
	invoked := g.ListInvokedServices()

	fmt.Printf("Provided services: %v\n", provided)
	fmt.Printf("Invoked services: %v\n", invoked)

	// Health check
	statuses := g.HealthCheck()
	fmt.Printf("Health check results: %d services checked\n", len(statuses))

	// Graceful shutdown (calls Shutdown() on services that implement it)
	fmt.Println("Shutting down services...")
	g.MustShutdown()

	// Output:
	// Services registered, but not yet created
	// Initializing database service...
	// Database service created: *g_test.PostgresService
	// Initializing cache service...
	// Cache service created: *g_test.RedisService
	// Provided services: [g_test.DatabaseService g_test.CacheService]
	// Invoked services: [g_test.DatabaseService g_test.CacheService]
	// Health check results: 2 services checked
	// Shutting down services...
}
