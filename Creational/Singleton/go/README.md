# Singleton Design Pattern - Real-World Examples (Go)

This example demonstrates the **Singleton Design Pattern** using real-world use cases commonly found in software engineering applications, with **thread-safe** implementation for Go's concurrent environment.

## Overview

The Singleton Pattern ensures a class has only one instance and provides a global point of access to it. This is useful when you need exactly one instance of a class to coordinate actions across the system.

## Real-World Use Cases

1. **Database Connection Managers** - Manage connection pools
2. **Loggers** - Centralized logging across the application
3. **Cache Managers** - Application-level caching
4. **Configuration Managers** - Application settings
5. **Service Locators** - Dependency injection containers

## Structure

```
go/
├── database_connection_manager.go  # Database connection singleton
├── logger.go                       # Logger singleton
├── cache_manager.go                # Cache manager singleton
├── main.go                         # Usage examples
├── go.mod                          # Go module file
└── README.md                       # This file
```

## Key Components

### 1. Database Connection Manager
- Manages database connections
- Ensures only one connection pool exists
- Used in ORMs like GORM, Ent, database/sql wrappers

### 2. Logger
- Centralized logging system
- Shared across all application modules
- Used in libraries like logrus, zap, zerolog

### 3. Cache Manager
- Application-level caching
- Shared cache across all modules
- Used in libraries like go-cache, bigcache, groupcache

## Thread-Safe Implementation

Go uses **goroutines** for concurrency, so thread safety is crucial. This implementation uses:

1. **sync.Once**: Ensures initialization happens only once, even with concurrent access
2. **sync.RWMutex**: Protects shared state from concurrent read/write access
3. **Lazy Initialization**: Instance created only when first accessed

## Benefits

1. **Single Instance**: Guarantees only one instance exists
2. **Thread Safety**: Safe for concurrent access via goroutines
3. **Global Access**: Easy access from anywhere in the application
4. **Lazy Initialization**: Instance created only when needed
5. **Resource Management**: Efficient use of resources (connections, memory)

## Usage

### Basic Usage

```go
// Get singleton instance
dbManager := GetDatabaseManagerInstance()
dbManager.Connect("postgresql://localhost:5432/mydb")

// Get the same instance from anywhere
sameManager := GetDatabaseManagerInstance()
fmt.Println(dbManager == sameManager) // true
```

### Logger Usage

```go
logger := GetLoggerInstance()
logger.SetLogLevel(LogLevelINFO)
logger.Info("Application started")
logger.Error("Error occurred", map[string]interface{}{"code": 500})
```

### Cache Manager Usage

```go
cache := GetCacheInstance()
cache.Set("user:123", userData, 60000) // TTL: 60 seconds
user, ok := cache.Get("user:123")
```

## Running the Example

```bash
# Navigate to the go directory
cd go

# Run the example
go run .

# Or build and run
go build -o singleton-example
./singleton-example
```

## Real-World Applications

### Gin Web Framework
```go
// Database connection
db := GetDatabaseManagerInstance()
db.Connect(os.Getenv("DATABASE_URL"))

// Logger middleware
logger := GetLoggerInstance()
router.Use(func(c *gin.Context) {
    logger.Info(fmt.Sprintf("%s %s", c.Request.Method, c.Request.URL.Path))
    c.Next()
})
```

### Go Services
```go
// Shared cache across services
cache := GetCacheInstance()

// Service A
cache.Set("data:key", data)

// Service B (different file/module)
cached, ok := GetCacheInstance().Get("data:key")
```

## Thread Safety Details

### sync.Once Pattern
```go
var (
    instance *MySingleton
    once     sync.Once
)

func GetInstance() *MySingleton {
    once.Do(func() {
        instance = &MySingleton{}
    })
    return instance
}
```

### Mutex Protection
```go
type MySingleton struct {
    data map[string]interface{}
    mu   sync.RWMutex // Protects data
}

func (m *MySingleton) Get(key string) interface{} {
    m.mu.RLock()         // Read lock
    defer m.mu.RUnlock()
    return m.data[key]
}

func (m *MySingleton) Set(key string, value interface{}) {
    m.mu.Lock()          // Write lock
    defer m.mu.Unlock()
    m.data[key] = value
}
```

## Design Pattern Benefits

- ✅ **Single Instance**: Guarantees only one instance
- ✅ **Thread Safety**: Safe for concurrent goroutines
- ✅ **Global Access**: Easy access from anywhere
- ✅ **Resource Efficiency**: Shared resources (connections, memory)
- ✅ **Lazy Initialization**: Created only when needed

## When to Use Singleton Pattern

- ✅ Need exactly one instance of a class
- ✅ Instance needs to be accessible globally
- ✅ Instance should be initialized lazily
- ✅ Shared resource management (database, cache, logger)
- ✅ Configuration that should be consistent across the app

## When NOT to Use Singleton Pattern

- ❌ When you need multiple instances
- ❌ When testing becomes difficult (hard to mock)
- ❌ When it creates hidden dependencies
- ❌ When it violates Single Responsibility Principle
- ❌ When it creates global state issues

## Go-Specific Considerations

1. **Goroutines**: Must be thread-safe for concurrent access
2. **sync.Once**: Idiomatic way to ensure single initialization
3. **Mutexes**: Use RWMutex for read-heavy workloads
4. **Package-Level Functions**: Common pattern in Go (not methods)
5. **No Classes**: Use structs and package-level functions

## Common Pitfalls

1. **Testing**: Hard to test due to global state
   - Solution: Use dependency injection when possible

2. **Hidden Dependencies**: Makes dependencies unclear
   - Solution: Document singleton usage clearly

3. **Global State**: Can lead to unexpected behavior
   - Solution: Keep state minimal and well-defined

4. **Memory Leaks**: Instance never gets garbage collected
   - Solution: Implement cleanup methods if needed

## Best Practices

1. **Thread Safety**: Always use sync.Once for initialization
2. **Mutex Protection**: Protect shared state with mutexes
3. **Lazy Initialization**: Create instance only when needed
4. **Testing**: Make singletons testable (consider dependency injection)
5. **Documentation**: Clearly document singleton usage

## Comparison with Other Patterns

### vs Factory Pattern
- **Factory**: Creates multiple instances
- **Singleton**: Ensures only one instance

### vs Dependency Injection
- **DI**: Provides dependencies from outside
- **Singleton**: Manages its own instance

## Extending the Example

To add new singleton types:

1. Create a new struct with sync.Once:
   ```go
   var (
       newInstance *NewSingleton
       newOnce     sync.Once
   )

   func GetNewInstance() *NewSingleton {
       newOnce.Do(func() {
           newInstance = &NewSingleton{
               mu: sync.RWMutex{},
           }
       })
       return newInstance
   }
   ```

2. Use it throughout the application:
   ```go
   instance := GetNewInstance()
   ```

That's it! The pattern is simple but powerful, especially with proper thread safety.

