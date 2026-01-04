# Singleton Design Pattern - Real-World Examples

This example demonstrates the **Singleton Design Pattern** using real-world use cases commonly found in software engineering applications.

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
ts/
├── DatabaseConnectionManager.ts  # Database connection singleton
├── Logger.ts                      # Logger singleton
├── CacheManager.ts                # Cache manager singleton
├── example.ts                     # Usage examples
└── README.md                      # This file
```

## Key Components

### 1. Database Connection Manager
- Manages database connections
- Ensures only one connection pool exists
- Used in ORMs like Sequelize, TypeORM, Prisma

### 2. Logger
- Centralized logging system
- Shared across all application modules
- Used in libraries like Winston, Pino, Bunyan

### 3. Cache Manager
- Application-level caching
- Shared cache across all modules
- Used in libraries like node-cache, memory-cache

## Implementation Characteristics

1. **Private Constructor**: Prevents direct instantiation
2. **Static Instance**: Holds the single instance
3. **Lazy Initialization**: Creates instance only when first accessed
4. **Global Access**: Provides static method to get instance

## Benefits

1. **Single Instance**: Guarantees only one instance exists
2. **Global Access**: Easy access from anywhere in the application
3. **Lazy Initialization**: Instance created only when needed
4. **Resource Management**: Efficient use of resources (connections, memory)
5. **Shared State**: Allows sharing state across the application

## Usage

### Basic Usage

```typescript
// Get singleton instance
const dbManager = DatabaseConnectionManager.getInstance();
dbManager.connect('postgresql://localhost:5432/mydb');

// Get the same instance from anywhere
const sameManager = DatabaseConnectionManager.getInstance();
console.log(dbManager === sameManager); // true
```

### Logger Usage

```typescript
const logger = Logger.getInstance();
logger.setLogLevel(LogLevel.INFO);
logger.info('Application started');
logger.error('Error occurred', { code: 500 });
```

### Cache Manager Usage

```typescript
const cache = CacheManager.getInstance();
cache.set('user:123', userData, 60000); // TTL: 60 seconds
const user = cache.get('user:123');
```

## Running the Example

```bash
# Compile TypeScript
tsc

# Run the example
node example.js
```

Or using ts-node:

```bash
ts-node example.ts
```

## Real-World Applications

### Express.js Applications
```typescript
// Database connection
const db = DatabaseConnectionManager.getInstance();
db.connect(process.env.DATABASE_URL);

// Logger
const logger = Logger.getInstance();
app.use((req, res, next) => {
  logger.info(`${req.method} ${req.path}`);
  next();
});
```

### Node.js Services
```typescript
// Shared cache across services
const cache = CacheManager.getInstance();

// Service A
cache.set('data:key', data);

// Service B (different file/module)
const cached = CacheManager.getInstance().get('data:key');
```

## Design Pattern Benefits

- ✅ **Single Instance**: Guarantees only one instance
- ✅ **Global Access**: Easy access from anywhere
- ✅ **Resource Efficiency**: Shared resources (connections, memory)
- ✅ **State Management**: Shared state across application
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

## Thread Safety Note

In JavaScript/TypeScript (single-threaded):
- No thread safety concerns
- Singleton is naturally thread-safe

In multi-threaded environments (like Node.js with worker threads):
- Additional synchronization may be needed
- Consider using locks or atomic operations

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

1. **Lazy Initialization**: Create instance only when needed
2. **Thread Safety**: Consider thread safety in multi-threaded environments
3. **Testing**: Make singletons testable (consider dependency injection)
4. **Documentation**: Clearly document singleton usage
5. **Cleanup**: Provide cleanup methods if needed

## Comparison with Other Patterns

### vs Factory Pattern
- **Factory**: Creates multiple instances
- **Singleton**: Ensures only one instance

### vs Dependency Injection
- **DI**: Provides dependencies from outside
- **Singleton**: Manages its own instance

## Extending the Example

To add new singleton types:

1. Create a new class with private constructor:
   ```typescript
   class NewSingleton {
     private static instance: NewSingleton | null = null;
     
     private constructor() {}
     
     public static getInstance(): NewSingleton {
       if (NewSingleton.instance === null) {
         NewSingleton.instance = new NewSingleton();
       }
       return NewSingleton.instance;
     }
   }
   ```

2. Use it throughout the application:
   ```typescript
   const instance = NewSingleton.getInstance();
   ```

That's it! The pattern is simple but powerful.

