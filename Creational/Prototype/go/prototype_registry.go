package main

import "fmt"

/**
 * Prototype Registry
 * Stores frequently used prototypes for quick cloning
 * This is a common pattern in software engineering to cache and reuse configurations
 */
type PrototypeRegistry struct {
	prototypes map[string]Prototype
}

// NewPrototypeRegistry creates a new prototype registry
func NewPrototypeRegistry() *PrototypeRegistry {
	return &PrototypeRegistry{
		prototypes: make(map[string]Prototype),
	}
}

// Register registers a prototype with a key
func (r *PrototypeRegistry) Register(key string, prototype Prototype) {
	r.prototypes[key] = prototype
	fmt.Printf("[Registry] Registered prototype: %s\n", key)
}

// Clone gets a cloned instance of a registered prototype
func (r *PrototypeRegistry) Clone(key string) Prototype {
	prototype, exists := r.prototypes[key]
	if !exists {
		fmt.Printf("[Registry] Prototype not found: %s\n", key)
		return nil
	}
	fmt.Printf("[Registry] Cloning prototype: %s\n", key)
	return prototype.Clone()
}

// Has checks if a prototype is registered
func (r *PrototypeRegistry) Has(key string) bool {
	_, exists := r.prototypes[key]
	return exists
}

// Unregister removes a prototype from registry
func (r *PrototypeRegistry) Unregister(key string) bool {
	_, exists := r.prototypes[key]
	if exists {
		delete(r.prototypes, key)
		fmt.Printf("[Registry] Unregistered prototype: %s\n", key)
	}
	return exists
}

// GetKeys returns all registered keys
func (r *PrototypeRegistry) GetKeys() []string {
	keys := make([]string, 0, len(r.prototypes))
	for k := range r.prototypes {
		keys = append(keys, k)
	}
	return keys
}

// Clear clears all prototypes
func (r *PrototypeRegistry) Clear() {
	r.prototypes = make(map[string]Prototype)
	fmt.Println("[Registry] Cleared all prototypes")
}

/**
 * Configuration Factory
 * Provides convenient methods to create and register common configurations
 */
type ConfigurationFactory struct {
	registry *PrototypeRegistry
}

// NewConfigurationFactory creates a new configuration factory
func NewConfigurationFactory(registry *PrototypeRegistry) *ConfigurationFactory {
	factory := &ConfigurationFactory{registry: registry}
	factory.initializeDefaultConfigs()
	return factory
}

// initializeDefaultConfigs initializes default configurations for common environments
func (f *ConfigurationFactory) initializeDefaultConfigs() {
	// Default Database Configurations
	devDbConfig := NewDatabaseConfig(
		"localhost", 5432, "myapp_dev", "dev_user", "dev_password",
		false, 30000, 10, 5,
	)

	prodDbConfig := NewDatabaseConfig(
		"db.production.com", 5432, "myapp_prod", "prod_user", "prod_password",
		true, 60000, 50, 20,
	)

	// Default API Client Configurations
	devHeaders := map[string]string{"X-Environment": "development"}
	devAPIConfig := NewAPIClientConfig(
		"https://api-dev.example.com", 5000, 3, devHeaders,
		true, false, 3600, 100,
	)

	prodHeaders := map[string]string{"X-Environment": "production"}
	prodAPIConfig := NewAPIClientConfig(
		"https://api.example.com", 10000, 5, prodHeaders,
		false, true, 7200, 1000,
	)

	// Default Application Configurations
	devFeatures := map[string]bool{
		"featureA": true,
		"featureB": true,
		"featureC": false,
	}
	devAppConfig := NewAppConfig(
		"development", true, "debug", devFeatures,
		devDbConfig, devAPIConfig,
	)

	prodFeatures := map[string]bool{
		"featureA": true,
		"featureB": false,
		"featureC": true,
	}
	prodAppConfig := NewAppConfig(
		"production", false, "error", prodFeatures,
		prodDbConfig, prodAPIConfig,
	)

	// Register all default configurations
	f.registry.Register("db.dev", devDbConfig)
	f.registry.Register("db.prod", prodDbConfig)
	f.registry.Register("api.dev", devAPIConfig)
	f.registry.Register("api.prod", prodAPIConfig)
	f.registry.Register("app.dev", devAppConfig)
	f.registry.Register("app.prod", prodAppConfig)
}

// GetDatabaseConfig gets a cloned database configuration for an environment
func (f *ConfigurationFactory) GetDatabaseConfig(environment string) *DatabaseConfig {
	key := "db." + environment
	cloned := f.registry.Clone(key)
	if cloned == nil {
		return nil
	}
	return cloned.(*DatabaseConfig)
}

// GetAPIConfig gets a cloned API client configuration for an environment
func (f *ConfigurationFactory) GetAPIConfig(environment string) *APIClientConfig {
	key := "api." + environment
	cloned := f.registry.Clone(key)
	if cloned == nil {
		return nil
	}
	return cloned.(*APIClientConfig)
}

// GetAppConfig gets a cloned application configuration for an environment
func (f *ConfigurationFactory) GetAppConfig(environment string) *AppConfig {
	key := "app." + environment
	cloned := f.registry.Clone(key)
	if cloned == nil {
		return nil
	}
	return cloned.(*AppConfig)
}

// RegisterConfig registers a custom configuration
func (f *ConfigurationFactory) RegisterConfig(key string, config Prototype) {
	f.registry.Register(key, config)
}

