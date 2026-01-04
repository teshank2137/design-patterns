# Prototype Design Pattern - Configuration Objects Example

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
ts/
├── Configuration.ts        # Prototype interfaces and implementations
├── PrototypeRegistry.ts    # Registry for caching prototypes
├── example.ts              # Usage examples
└── README.md               # This file
```

## Key Components

### 1. Prototype Interface
Defines the `clone()` method that all prototypes must implement.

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

```typescript
const defaultConfig = new DatabaseConfig('localhost', 5432, 'myapp', 'user', 'pass');

// Clone the configuration
const clonedConfig = defaultConfig.clone();

// Customize the clone
clonedConfig.setHost('staging.example.com');
clonedConfig.setDatabase('myapp_staging');
```

### Using Prototype Registry

```typescript
const registry = new PrototypeRegistry();
const factory = new ConfigurationFactory(registry);

// Get cloned configurations
const devConfig = factory.getDatabaseConfig('dev');
const prodConfig = factory.getDatabaseConfig('prod');
```

### Deep Cloning with Nested Objects

```typescript
const appConfig = new AppConfig('development', true, 'debug', features, dbConfig, apiConfig);

// Clone includes nested configurations
const cloned = appConfig.clone();
cloned.getDatabaseConfig().setHost('new-host'); // Doesn't affect original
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

### Spring Boot (Java)
```java
@ConfigurationProperties
public class DatabaseConfig {
    // Properties
}

// Clone for different environments
DatabaseConfig devConfig = defaultConfig.clone();
devConfig.setHost("dev-db.example.com");
```

### Django (Python)
```python
# settings.py
DATABASES = {
    'default': default_db_config.clone(),
    'staging': default_db_config.clone()
}
```

### Express.js (Node.js)
```javascript
const config = require('./config/default');
const devConfig = Object.assign({}, config); // Shallow clone
const prodConfig = { ...config }; // Spread operator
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

## Comparison with Other Patterns

### vs Factory Pattern
- **Factory**: Creates new objects from scratch
- **Prototype**: Clones existing objects

### vs Builder Pattern
- **Builder**: Constructs complex objects step by step
- **Prototype**: Clones existing objects quickly

## Deep vs Shallow Copy

This implementation uses **deep copying** for nested objects:
- Maps are cloned (new Map instance)
- Nested configurations are cloned recursively
- Ensures complete independence between original and clone

## Extending the Example

To add new configuration types:

1. Implement the `Prototype` interface:
   ```typescript
   class NewConfig implements Prototype {
     clone(): NewConfig {
       // Return deep copy
     }
   }
   ```

2. Register in the factory:
   ```typescript
   registry.register('new.config', newConfigInstance);
   ```

That's it! No need to modify existing code.

