// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package g

import (
	"fmt"
	"sync"

	"github.com/samber/do/v2"
)

// Provider represents a service provider function.
type Provider[T any] func() (T, error)

// ProviderWithDeps represents a service provider function that can access other services.
type ProviderWithDeps[T any] func(container *Container) (T, error)

// Container represents a dependency injection container.
type Container struct {
	injector do.Injector
}

// HealthCheck performs health checks on all registered services.
func (c *Container) HealthCheck() map[string]error {
	return c.injector.HealthCheck()
}

// HealthCheckNamed performs a health check on a specific named service.
func (c *Container) HealthCheckNamed(name string) error {
	return do.HealthCheckNamed(c.injector, name)
}

// Shutdown gracefully shuts down all services in reverse order of their initialization.
func (c *Container) Shutdown() *do.ShutdownErrors {
	return c.injector.Shutdown()
}

// ShutdownNamed shuts down a specific named service.
func (c *Container) ShutdownNamed(name string) error {
	return do.ShutdownNamed(c.injector, name)
}

// MustShutdown gracefully shuts down all services, panicking on error.
func (c *Container) MustShutdown() {
	shutdownErrors := c.injector.Shutdown()
	if shutdownErrors != nil && len(*shutdownErrors) > 0 {
		panic(fmt.Sprintf("shutdown errors: %v", shutdownErrors))
	}
}

// MustShutdownNamed shuts down a specific named service, panicking on error.
func (c *Container) MustShutdownNamed(name string) {
	do.MustShutdownNamed(c.injector, name)
}

// ListProvidedServices returns a list of all provided service names.
func (c *Container) ListProvidedServices() []string {
	services := c.injector.ListProvidedServices()
	result := make([]string, len(services))
	for i, service := range services {
		result[i] = service.Service
	}
	return result
}

// ListInvokedServices returns a list of all invoked service names.
func (c *Container) ListInvokedServices() []string {
	services := c.injector.ListInvokedServices()
	result := make([]string, len(services))
	for i, service := range services {
		result[i] = service.Service
	}
	return result
}

// Clone creates a new container that shares service registrations
// but not invoked service states. This is useful for testing.
func (c *Container) Clone() *Container {
	if rootScope, ok := c.injector.(*do.RootScope); ok {
		return &Container{injector: rootScope.Clone()}
	}
	// Fallback: create a new container
	return &Container{injector: do.New()}
}

var (
	// defaultContainer is the default dependency injection container for GoFrame.
	defaultContainer *Container
	// containerOnce ensures the default container is initialized only once.
	containerOnce sync.Once
)

// getDefaultContainer returns the default dependency injection container.
// It initializes the container on first call using sync.Once for thread safety.
func getDefaultContainer() *Container {
	containerOnce.Do(func() {
		defaultContainer = &Container{
			injector: do.New(),
		}
	})
	return defaultContainer
}

// Provide registers a service provider function for type T.
// The provider function will be called lazily when the service is first requested.
//
// Example:
//
//	type UserService struct {
//	    db *sql.DB
//	}
//
//	g.Provide(func() (*UserService, error) {
//	    db := g.MustInvoke[*sql.DB]()
//	    return &UserService{db: db}, nil
//	})
func Provide[T any](provider Provider[T]) {
	do.Provide(getDefaultContainer().injector, func(injector do.Injector) (T, error) {
		return provider()
	})
}

// ProvideDeps registers a service provider function that can access other services.
// Use this when your service depends on other services.
//
// Example:
//
//	g.ProvideDeps(func(c *g.Container) (*UserService, error) {
//	    db := ContainerInvoke[*sql.DB](c)
//	    cache := ContainerInvoke[*RedisClient](c)
//	    return &UserService{db: db, cache: cache}, nil
//	})
func ProvideDeps[T any](provider ProviderWithDeps[T]) {
	container := getDefaultContainer()
	do.Provide(container.injector, func(injector do.Injector) (T, error) {
		return provider(container)
	})
}

// ProvideNamed registers a named service provider function for type T.
// This allows multiple instances of the same type to be registered with different names.
//
// Example:
//
//	g.ProvideNamed("primary", func() (*sql.DB, error) {
//	    return sql.Open("mysql", "primary_db_dsn")
//	})
//	g.ProvideNamed("secondary", func() (*sql.DB, error) {
//	    return sql.Open("mysql", "secondary_db_dsn")
//	})
func ProvideNamed[T any](name string, provider Provider[T]) {
	do.ProvideNamed(getDefaultContainer().injector, name, func(injector do.Injector) (T, error) {
		return provider()
	})
}

// ProvideNamedDeps registers a named service provider function that can access other services.
func ProvideNamedDeps[T any](name string, provider ProviderWithDeps[T]) {
	container := getDefaultContainer()
	do.ProvideNamed(container.injector, name, func(injector do.Injector) (T, error) {
		return provider(container)
	})
}

// ProvideValue registers a concrete value as a service.
// The value is stored immediately and returned whenever the service is requested.
//
// Example:
//
//	type Config struct {
//	    DatabaseURL string
//	    APIKey      string
//	}
//
//	g.ProvideValue(Config{
//	    DatabaseURL: "postgres://localhost/mydb",
//	    APIKey:      "secret-key",
//	})
func ProvideValue[T any](value T) {
	do.ProvideValue(getDefaultContainer().injector, value)
}

// ProvideNamedValue registers a concrete value as a named service.
//
// Example:
//
//	g.ProvideNamedValue("database-url", "postgres://localhost/mydb")
//	g.ProvideNamedValue("api-key", "secret-key")
func ProvideNamedValue[T any](name string, value T) {
	do.ProvideNamedValue(getDefaultContainer().injector, name, value)
}

// Invoke retrieves a service instance of type T from the container.
// Returns an error if the service is not registered or if there's an error during creation.
//
// Example:
//
//	userService, err := g.Invoke[*UserService]()
//	if err != nil {
//	    log.Fatal(err)
//	}
func Invoke[T any]() (T, error) {
	return do.Invoke[T](getDefaultContainer().injector)
}

// InvokeNamed retrieves a named service instance of type T from the container.
//
// Example:
//
//	primaryDB, err := g.InvokeNamed[*sql.DB]("primary")
//	if err != nil {
//	    log.Fatal(err)
//	}
func InvokeNamed[T any](name string) (T, error) {
	return do.InvokeNamed[T](getDefaultContainer().injector, name)
}

// MustInvoke retrieves a service instance of type T from the container.
// Panics if the service is not registered or if there's an error during creation.
// This is a convenience method for cases where you're certain the service exists.
//
// Example:
//
//	userService := g.MustInvoke[*UserService]()
func MustInvoke[T any]() T {
	return do.MustInvoke[T](getDefaultContainer().injector)
}

// MustInvokeNamed retrieves a named service instance of type T from the container.
// Panics if the service is not registered or if there's an error during creation.
//
// Example:
//
//	primaryDB := g.MustInvokeNamed[*sql.DB]("primary")
func MustInvokeNamed[T any](name string) T {
	return do.MustInvokeNamed[T](getDefaultContainer().injector, name)
}

// Override replaces an existing service registration with a new provider.
// This is useful for testing or dynamic service replacement.
//
// Example:
//
//	// Original registration
//	g.Provide(func() (UserService, error) {
//	    return &RealUserService{}, nil
//	})
//
//	// Override for testing
//	g.Override(func() (UserService, error) {
//	    return &MockUserService{}, nil
//	})
func Override[T any](provider Provider[T]) {
	do.Override(getDefaultContainer().injector, func(injector do.Injector) (T, error) {
		return provider()
	})
}

// OverrideDeps replaces an existing service registration with a new provider that can access other services.
func OverrideDeps[T any](provider ProviderWithDeps[T]) {
	container := getDefaultContainer()
	do.Override(container.injector, func(injector do.Injector) (T, error) {
		return provider(container)
	})
}

// OverrideNamed replaces an existing named service registration with a new provider.
func OverrideNamed[T any](name string, provider Provider[T]) {
	do.OverrideNamed(getDefaultContainer().injector, name, func(injector do.Injector) (T, error) {
		return provider()
	})
}

// OverrideNamedDeps replaces an existing named service registration with a new provider that can access other services.
func OverrideNamedDeps[T any](name string, provider ProviderWithDeps[T]) {
	container := getDefaultContainer()
	do.OverrideNamed(container.injector, name, func(injector do.Injector) (T, error) {
		return provider(container)
	})
}

// OverrideValue replaces an existing service registration with a concrete value.
func OverrideValue[T any](value T) {
	do.OverrideValue(getDefaultContainer().injector, value)
}

// OverrideNamedValue replaces an existing named service registration with a concrete value.
func OverrideNamedValue[T any](name string, value T) {
	do.OverrideNamedValue(getDefaultContainer().injector, name, value)
}

// HealthCheck performs health checks on all registered services that implement
// the Healthcheckable interface.
//
// Returns a map where keys are service names and values are health check errors.
// A nil error indicates the service is healthy.
//
// Example:
//
//	statuses := g.HealthCheck()
//	for serviceName, err := range statuses {
//	    if err != nil {
//	        log.Printf("Service %s is unhealthy: %v", serviceName, err)
//	    }
//	}
func HealthCheck() map[string]error {
	return getDefaultContainer().HealthCheck()
}

// HealthCheckNamed performs a health check on a specific named service.
func HealthCheckNamed(name string) error {
	return getDefaultContainer().HealthCheckNamed(name)
}

// Shutdown gracefully shuts down all services in reverse order of their initialization.
// Services that implement the Shutdownable interface will have their Shutdown method called.
//
// Example:
//
//	// At application shutdown
//	shutdownErrors := g.Shutdown()
//	if shutdownErrors != nil && len(*shutdownErrors) > 0 {
//	    log.Printf("Errors during shutdown: %v", shutdownErrors)
//	}
func Shutdown() *do.ShutdownErrors {
	if defaultContainer != nil {
		return defaultContainer.Shutdown()
	}
	return nil
}

// ShutdownNamed shuts down a specific named service.
func ShutdownNamed(name string) error {
	return getDefaultContainer().ShutdownNamed(name)
}

// MustShutdown gracefully shuts down all services, panicking on error.
func MustShutdown() {
	if defaultContainer != nil {
		defaultContainer.MustShutdown()
	}
}

// MustShutdownNamed shuts down a specific named service, panicking on error.
func MustShutdownNamed(name string) {
	getDefaultContainer().MustShutdownNamed(name)
}

// ListProvidedServices returns a list of all provided service names.
func ListProvidedServices() []string {
	return getDefaultContainer().ListProvidedServices()
}

// ListInvokedServices returns a list of all invoked service names.
func ListInvokedServices() []string {
	return getDefaultContainer().ListInvokedServices()
}

// Clone creates a new container that shares service registrations
// but not invoked service states. This is useful for testing.
//
// Example:
//
//	func TestUserService(t *testing.T) {
//	    testContainer := g.Clone()
//	    defer testContainer.Shutdown()
//
//	    // Override with mock for testing
//	    ContainerOverride[Database](testContainer, func() (Database, error) {
//	        return &MockDatabase{}, nil
//	    })
//
//	    userService := ContainerMustInvoke[*UserService](testContainer)
//	    // ... test with mocked dependencies
//	}
func Clone() *Container {
	return getDefaultContainer().Clone()
}

// GetContainer returns the default container instance.
// This is useful for advanced use cases where you need direct access to the container.
func GetContainer() *Container {
	return getDefaultContainer()
}

// Container operation functions for working with specific containers (useful for testing)

// ContainerProvide registers a service provider function in the specified container.
func ContainerProvide[T any](container *Container, provider Provider[T]) {
	do.Provide(container.injector, func(injector do.Injector) (T, error) {
		return provider()
	})
}

// ContainerProvideDeps registers a service provider function that can access other services in the specified container.
func ContainerProvideDeps[T any](container *Container, provider ProviderWithDeps[T]) {
	do.Provide(container.injector, func(injector do.Injector) (T, error) {
		return provider(container)
	})
}

// ContainerProvideValue registers a concrete value as a service in the specified container.
func ContainerProvideValue[T any](container *Container, value T) {
	do.ProvideValue(container.injector, value)
}

// ContainerInvoke retrieves a service instance from the specified container.
func ContainerInvoke[T any](container *Container) (T, error) {
	return do.Invoke[T](container.injector)
}

// ContainerMustInvoke retrieves a service instance from the specified container, panicking on error.
func ContainerMustInvoke[T any](container *Container) T {
	return do.MustInvoke[T](container.injector)
}

// ContainerOverride replaces an existing service registration in the specified container.
func ContainerOverride[T any](container *Container, provider Provider[T]) {
	do.Override(container.injector, func(injector do.Injector) (T, error) {
		return provider()
	})
}

// ContainerOverrideDeps replaces an existing service registration with a provider that can access other services.
func ContainerOverrideDeps[T any](container *Container, provider ProviderWithDeps[T]) {
	do.Override(container.injector, func(injector do.Injector) (T, error) {
		return provider(container)
	})
}

// ContainerOverrideValue replaces an existing service registration with a concrete value.
func ContainerOverrideValue[T any](container *Container, value T) {
	do.OverrideValue(container.injector, value)
}
