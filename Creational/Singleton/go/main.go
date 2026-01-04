package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║     SINGLETON PATTERN - Real-World Examples              ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")

	// Example 1: Database Connection Manager
	fmt.Println("\n\n📋 EXAMPLE 1: Database Connection Manager")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Get singleton instance
	dbManager1 := GetDatabaseManagerInstance()
	dbManager1.Connect("postgresql://localhost:5432/mydb")

	// Try to get another instance - should return the same one
	dbManager2 := GetDatabaseManagerInstance()
	fmt.Println("\n✅ Same instance?", dbManager1 == dbManager2)
	fmt.Println("✅ Connection string:", dbManager2.GetConnectionString())
	fmt.Println("✅ Is connected:", dbManager2.IsConnected())

	// Example 2: Logger
	fmt.Println("\n\n📋 EXAMPLE 2: Logger Singleton")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Get logger instance from different parts of the application
	logger1 := GetLoggerInstance()
	logger1.SetLogLevel(LogLevelDEBUG)
	logger1.Info("Application started")
	logger1.Debug("Debug information", map[string]interface{}{"userId": 123, "action": "login"})

	// Another part of the application gets the same logger
	logger2 := GetLoggerInstance()
	logger2.Warn("This is a warning")
	logger2.Error("This is an error", map[string]interface{}{"code": 500, "message": "Internal error"})

	fmt.Println("\n✅ Same logger instance?", logger1 == logger2)
	fmt.Println("✅ Log level:", logger2.GetLogLevel())
	fmt.Println("✅ Total logs:", len(logger2.GetLogs()))

	// Example 3: Cache Manager
	fmt.Println("\n\n📋 EXAMPLE 3: Cache Manager Singleton")
	fmt.Println("═══════════════════════════════════════════════════════════")

	cache1 := GetCacheInstance()
	cache1.Set("user:123", map[string]interface{}{"id": 123, "name": "John Doe", "email": "john@example.com"}, 5000)
	cache1.Set("product:456", map[string]interface{}{"id": 456, "name": "Laptop", "price": 999.99}, 10000)
	cache1.Set("config:app", map[string]interface{}{"theme": "dark", "language": "en"})

	// Another part of the application uses the same cache
	cache2 := GetCacheInstance()
	user, _ := cache2.Get("user:123")
	product, _ := cache2.Get("product:456")
	config, _ := cache2.Get("config:app")

	fmt.Println("\n✅ Same cache instance?", cache1 == cache2)
	fmt.Println("✅ User from cache:", user)
	fmt.Println("✅ Product from cache:", product)
	fmt.Println("✅ Config from cache:", config)
	fmt.Println("✅ Cache size:", cache2.Size())
	fmt.Println("✅ Cache keys:", cache2.Keys())

	// Example 4: Multiple Access Points
	fmt.Println("\n\n📋 EXAMPLE 4: Multiple Access Points (Same Instance)")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Simulate different modules accessing the same singleton
	userService := NewUserService()
	productService := NewProductService()

	fmt.Println("\n--- Using services ---")
	user1 := userService.GetUser(1)
	user2 := userService.GetUser(1) // Should be from cache
	product1 := productService.GetProduct(1)

	fmt.Println("\n✅ User 1:", user1)
	fmt.Println("✅ User 2 (cached):", user2)
	fmt.Println("✅ Product 1:", product1)

	// Example 5: Thread Safety Demonstration
	fmt.Println("\n\n📋 EXAMPLE 5: Thread Safety (Goroutines)")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Test concurrent access
	var wg sync.WaitGroup
	instances := make([]*DatabaseConnectionManager, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			instances[index] = GetDatabaseManagerInstance()
		}(i)
	}

	wg.Wait()

	// Check if all instances are the same
	allSame := true
	for i := 1; i < 10; i++ {
		if instances[0] != instances[i] {
			allSame = false
			break
		}
	}

	fmt.Println("✅ All instances from concurrent access are the same?", allSame)
	fmt.Println("✅ Instance count check:", len(instances) == 10)

	// Example 6: Real-World Scenario - Application Initialization
	fmt.Println("\n\n📋 EXAMPLE 6: Application Initialization Pattern")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Simulate application startup
	initializeApplication()

	// Example 7: Shared State Across Application
	fmt.Println("\n\n📋 EXAMPLE 7: Shared State Across Application")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Different parts of the application can share state through singletons
	sharedLogger := GetLoggerInstance()
	sharedCache := GetCacheInstance()

	// Module A
	sharedLogger.Info("Module A: Setting shared data")
	sharedCache.Set("shared:data", map[string]interface{}{"module": "A", "timestamp": time.Now().Unix()})

	// Module B (different part of application)
	sharedLogger.Info("Module B: Reading shared data")
	sharedData, _ := sharedCache.Get("shared:data")
	fmt.Println("✅ Shared data:", sharedData)

	// Module C
	sharedLogger.Info("Module C: Updating shared data")
	if data, ok := sharedData.(map[string]interface{}); ok {
		data["module"] = "C"
		data["updated"] = time.Now().Unix()
		sharedCache.Set("shared:data", data)
	}

	updatedData, _ := sharedCache.Get("shared:data")
	fmt.Println("✅ Updated shared data:", updatedData)
}

// UserService demonstrates using singletons in services
type UserService struct {
	logger *Logger
	cache  *CacheManager
}

func NewUserService() *UserService {
	return &UserService{
		logger: GetLoggerInstance(),
		cache:  GetCacheInstance(),
	}
}

func (u *UserService) GetUser(id int) interface{} {
	u.logger.Info(fmt.Sprintf("Fetching user %d", id))

	// Check cache first
	key := fmt.Sprintf("user:%d", id)
	if cached, ok := u.cache.Get(key); ok {
		u.logger.Debug("User found in cache")
		return cached
	}

	// Simulate database fetch
	user := map[string]interface{}{
		"id":    id,
		"name":  fmt.Sprintf("User %d", id),
		"email": fmt.Sprintf("user%d@example.com", id),
	}
	u.cache.Set(key, user, 60000) // 60 seconds
	u.logger.Info(fmt.Sprintf("User %d fetched and cached", id))
	return user
}

// ProductService demonstrates using singletons in services
type ProductService struct {
	logger *Logger
	cache  *CacheManager
}

func NewProductService() *ProductService {
	return &ProductService{
		logger: GetLoggerInstance(),
		cache:  GetCacheInstance(),
	}
}

func (p *ProductService) GetProduct(id int) interface{} {
	p.logger.Info(fmt.Sprintf("Fetching product %d", id))

	key := fmt.Sprintf("product:%d", id)
	if cached, ok := p.cache.Get(key); ok {
		p.logger.Debug("Product found in cache")
		return cached
	}

	product := map[string]interface{}{
		"id":    id,
		"name":  fmt.Sprintf("Product %d", id),
		"price": 99.99,
	}
	p.cache.Set(key, product, 60000)
	p.logger.Info(fmt.Sprintf("Product %d fetched and cached", id))
	return product
}

// initializeApplication simulates application initialization
func initializeApplication() {
	logger := GetLoggerInstance()
	logger.Info("Initializing application...")

	dbManager := GetDatabaseManagerInstance()
	dbManager.Connect("postgresql://localhost:5432/myapp")
	logger.Info("Database connected")

	cache := GetCacheInstance()
	cache.SetDefaultTTL(3600000) // 1 hour
	logger.Info("Cache initialized")

	logger.Info("Application initialized successfully")
}

