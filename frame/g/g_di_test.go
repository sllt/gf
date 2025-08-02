// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package g_test

import (
	"fmt"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/test/gtest"
)

// Test interfaces and implementations
type TestDatabase interface {
	Connect() string
	HealthCheck() error
	Shutdown() error
}

type MockTestDatabase struct {
	dsn string
}

func (m *MockTestDatabase) Connect() string {
	return fmt.Sprintf("Connected to: %s", m.dsn)
}

func (m *MockTestDatabase) HealthCheck() error {
	return nil
}

func (m *MockTestDatabase) Shutdown() error {
	return nil
}

type TestUserService struct {
	db TestDatabase
}

func (u *TestUserService) GetUser(id int) string {
	return fmt.Sprintf("User %d from %s", id, u.db.Connect())
}

type Config struct {
	DatabaseDSN string
	APIKey      string
}

func TestProvideAndInvoke(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// Clean up any existing registrations
		g.Shutdown()

		// Provide a config value
		config := Config{
			DatabaseDSN: "postgres://localhost/test",
			APIKey:      "test-api-key",
		}
		g.ProvideValue(config)

		// Provide database service
		g.Provide(func() (TestDatabase, error) {
			cfg := g.MustInvoke[Config]()
			return &MockTestDatabase{dsn: cfg.DatabaseDSN}, nil
		})

		// Provide user service
		g.ProvideDeps(func(c *g.Container) (*TestUserService, error) {
			db := g.ContainerMustInvoke[TestDatabase](c)
			return &TestUserService{db: db}, nil
		})

		// Test invoking services
		userService, err := g.Invoke[*TestUserService]()
		t.AssertNil(err)
		t.AssertNE(userService, nil)

		result := userService.GetUser(123)
		t.Assert(result, "User 123 from Connected to: postgres://localhost/test")

		// Test MustInvoke
		userService2 := g.MustInvoke[*TestUserService]()
		t.AssertNE(userService2, nil)
		t.Assert(userService, userService2) // Should be the same instance (singleton)
	})
}

func TestNamedServices(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// Clean up any existing registrations
		g.Shutdown()

		// Provide named database services
		g.ProvideNamed("primary", func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "postgres://primary/db"}, nil
		})

		g.ProvideNamed("secondary", func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "postgres://secondary/db"}, nil
		})

		// Provide named values
		g.ProvideNamedValue("primary-key", "primary-api-key")
		g.ProvideNamedValue("secondary-key", "secondary-api-key")

		// Test invoking named services
		primaryDB, err := g.InvokeNamed[TestDatabase]("primary")
		t.AssertNil(err)
		t.Assert(primaryDB.Connect(), "Connected to: postgres://primary/db")

		secondaryDB := g.MustInvokeNamed[TestDatabase]("secondary")
		t.Assert(secondaryDB.Connect(), "Connected to: postgres://secondary/db")

		// Test invoking named values
		primaryKey, err := g.InvokeNamed[string]("primary-key")
		t.AssertNil(err)
		t.Assert(primaryKey, "primary-api-key")

		secondaryKey := g.MustInvokeNamed[string]("secondary-key")
		t.Assert(secondaryKey, "secondary-api-key")
	})
}

func TestOverride(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// Clean up any existing registrations
		g.Shutdown()

		// Original registration
		g.Provide(func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "original-db"}, nil
		})

		// Test original
		db1 := g.MustInvoke[TestDatabase]()
		t.Assert(db1.Connect(), "Connected to: original-db")

		// Override with new implementation
		g.Override(func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "overridden-db"}, nil
		})

		// Test override - should get new instance
		db2 := g.MustInvoke[TestDatabase]()
		t.Assert(db2.Connect(), "Connected to: overridden-db")

		// Test override value
		g.ProvideValue("original-value")
		original := g.MustInvoke[string]()
		t.Assert(original, "original-value")

		g.OverrideValue("overridden-value")
		overridden := g.MustInvoke[string]()
		t.Assert(overridden, "overridden-value")
	})
}

func TestHealthCheck(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// Clean up any existing registrations
		g.Shutdown()

		// Provide a service that implements health check
		g.Provide(func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "health-test-db"}, nil
		})

		// Invoke the service first
		_ = g.MustInvoke[TestDatabase]()

		// Perform health check
		statuses := g.HealthCheck()
		t.AssertGT(len(statuses), 0)

		// All services should be healthy (no errors)
		for serviceName, err := range statuses {
			if err != nil {
				t.Fatalf("Service %s should be healthy, but got error: %v", serviceName, err)
			}
		}
	})
}

func TestListServices(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// Clean up any existing registrations
		g.Shutdown()

		// Provide some services
		g.ProvideValue("test-string")
		g.Provide(func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "list-test-db"}, nil
		})

		// Check provided services
		provided := g.ListProvidedServices()
		t.AssertGT(len(provided), 0)

		// Invoke a service
		_ = g.MustInvoke[TestDatabase]()

		// Check invoked services
		invoked := g.ListInvokedServices()
		t.AssertGT(len(invoked), 0)
	})
}

func TestCloneInjector(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// Clean up any existing registrations
		g.Shutdown()

		// Provide a service in the main container
		g.Provide(func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "main-db"}, nil
		})

		// Clone the container
		clonedContainer := g.Clone()
		defer clonedContainer.Shutdown()

		// Override in the cloned container
		g.ContainerOverride[TestDatabase](clonedContainer, func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "cloned-db"}, nil
		})

		// Test main container still has original
		mainDB := g.MustInvoke[TestDatabase]()
		t.Assert(mainDB.Connect(), "Connected to: main-db")

		// Test cloned container has override
		clonedDB := g.ContainerMustInvoke[TestDatabase](clonedContainer)
		t.Assert(clonedDB.Connect(), "Connected to: cloned-db")
	})
}

func TestShutdown(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// Clean up any existing registrations
		g.Shutdown()

		// Provide a service
		g.Provide(func() (TestDatabase, error) {
			return &MockTestDatabase{dsn: "shutdown-test-db"}, nil
		})

		// Invoke the service
		_ = g.MustInvoke[TestDatabase]()

		// Test shutdown
		shutdownErrors := g.Shutdown()
		t.Assert(shutdownErrors == nil || len(*shutdownErrors) == 0, true)

		// Test MustShutdown (should not panic when already shut down)
		g.MustShutdown()
	})
}
