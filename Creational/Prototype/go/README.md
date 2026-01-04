# Prototype Design Pattern - Configuration Objects Example (Go)

This example demonstrates the **Prototype Design Pattern** using a real-world use case: **Configuration Objects**. This pattern is widely used in software engineering for cloning and customizing configurations for different environments, services, or use cases.

## Overview

The Prototype Pattern creates objects by cloning existing instances rather than creating new ones from scratch. This is especially useful when:
- Object creation is expensive
- You need multiple similar objects with slight variations
- You want to avoid subclassing
- You need to create objects at runtime

## Real-World Use Case

Configuration objects are cloned extensively in software engineering:
- **Environment Configurations**: Dev, Staging, Production
- **Service Configurations**: Different API clients, database connections
- **Framework Configurations**: Spring Boot, Django, Express.js, Laravel
- **Application Settings**: Feature flags, logging, caching settings

## Structure

```
go/
├── configuration.go       # Prototype interfaces and implementations
├── prototype_registry.go  # Registry for caching prototypes
├── main.go                # Usage examples
├── go.mod                 # Go module file
└── README.md              # This file
```

## Key Components

### 1. Prototype Interface
Defines the `Clone()` method that all prototypes must implement.

### 2. Concrete Prototypes
- **DatabaseConfig**: Database connection settings
- **APIClientConfig**: API client configuration
- **AppConfig**: Application-wide settings (contains nested configs)

### 3. Prototype Registry
Stores frequently used prototypes for quick cloning and reuse.

### 4. Configuration Factory
Provides convenient methods to create and register common configurations.

## Benefits

1. **Performance**: Cloning is faster than creating from scratch
2. **Flexibility**: Easy to customize cloned objects
3. **Consistency**: Base configurations remain unchanged
4. **Memory Efficiency**: Share common configurations via registry
5. **Runtime Configuration**: Create configurations dynamically

## Usage

### Basic Cloning

```go
defaultConfig := NewDatabaseConfig("localhost", 5432, "myapp", "user", "pass", false, 30000, 10, 5)

// Clone the configuration
clonedConfig := defaultConfig.Clone().(*DatabaseConfig)

// Customize the clone
clonedConfig.SetHost("staging.example.com")
clonedConfig.SetDatabase("myapp_staging")
```

### Using Prototype Registry

```go
registry := NewPrototypeRegistry()
factory := NewConfigurationFactory(registry)

// Get cloned configurations
devConfig := factory.GetDatabaseConfig("dev")
prodConfig := factory.GetDatabaseConfig("prod")
```

### Deep Cloning with Nested Objects

```go
appConfig := NewAppConfig("development", true, "debug", features, dbConfig, apiConfig)

// Clone includes nested configurations
cloned := appConfig.Clone().(*AppConfig)
cloned.GetDatabaseConfig().SetHost("new-host") // Doesn't affect original
```

## Running the Example

```bash
# Navigate to the go directory
cd go

# Run the example
go run .

# Or build and run
go build -o prototype-example
./prototype-example
```

## Real-World Applications

### GORM (Go ORM)
```go
// Clone database configuration
dbConfig := defaultDBConfig.Clone().(*DatabaseConfig)
dbConfig.SetHost("staging-db.example.com")
```

### Viper (Configuration Management)
```go
// Clone configuration for different environments
config := viper.Get("default").Clone()
config.Set("database.host", "staging-db.example.com")
```

## Design Pattern Benefits

- ✅ **Performance**: Avoid expensive object creation
- ✅ **Flexibility**: Customize without modifying originals
- ✅ **Consistency**: Maintain base configurations
- ✅ **Memory Efficiency**: Share prototypes via registry
- ✅ **Runtime Creation**: Build configurations dynamically

## When to Use Prototype Pattern

- ✅ Object creation is expensive
- ✅ Need many similar objects with slight variations
- ✅ Want to avoid subclassing
- ✅ Need to create objects at runtime
- ✅ Want to hide complexity of object creation

## Go-Specific Features

- **Interface Satisfaction**: Implicit interface implementation
- **Type Assertions**: Use type assertions for cloned objects
- **Deep Copying**: Manual deep copy for maps and nested structs
- **Pointer Receivers**: Efficient for configuration objects

## Deep vs Shallow Copy

This implementation uses **deep copying** for nested objects:
- Maps are cloned (new map instance with copied values)
- Nested configurations are cloned recursively
- Ensures complete independence between original and clone

## Extending the Example

To add new configuration types:

1. Implement the `Prototype` interface:
   ```go
   type NewConfig struct {
       // fields
   }

   func (n *NewConfig) Clone() Prototype {
       // Return deep copy
   }
   ```

2. Register in the factory:
   ```go
   registry.Register("new.config", newConfigInstance)
   ```

That's it! No need to modify existing code.

