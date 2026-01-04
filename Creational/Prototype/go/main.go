package main

import "fmt"

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║     PROTOTYPE PATTERN - Configuration Example            ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")

	// Example 1: Basic Cloning
	fmt.Println("\n\n📋 EXAMPLE 1: Basic Cloning")
	fmt.Println("═══════════════════════════════════════════════════════════")

	defaultDbConfig := NewDatabaseConfig(
		"localhost", 5432, "myapp", "admin", "password",
		false, 30000, 10, 5,
	)

	fmt.Println("\nOriginal:", defaultDbConfig.GetSummary())

	// Clone the configuration
	clonedConfig := defaultDbConfig.Clone().(*DatabaseConfig)
	fmt.Println("Cloned:", clonedConfig.GetSummary())

	// Modify the cloned configuration
	clonedConfig.SetHost("staging.example.com")
	clonedConfig.SetDatabase("myapp_staging")
	clonedConfig.SetSSL(true)

	fmt.Println("\nAfter modification:")
	fmt.Println("Original:", defaultDbConfig.GetSummary())
	fmt.Println("Cloned:", clonedConfig.GetSummary())
	fmt.Println("✅ Original remains unchanged!")

	// Example 2: Cloning Complex Objects
	fmt.Println("\n\n📋 EXAMPLE 2: Cloning Complex Objects with Nested Data")
	fmt.Println("═══════════════════════════════════════════════════════════")

	apiHeaders := map[string]string{
		"Authorization": "Bearer token123",
		"Content-Type":  "application/json",
		"X-API-Key":     "key123",
	}
	apiConfig := NewAPIClientConfig(
		"https://api.example.com", 5000, 3, apiHeaders,
		true, true, 3600, 100,
	)

	fmt.Println("\nOriginal API Config:", apiConfig.GetSummary())
	fmt.Println("Original Headers:", apiConfig.GetHeaders())

	clonedAPIConfig := apiConfig.Clone().(*APIClientConfig)
	clonedAPIConfig.SetBaseURL("https://api-staging.example.com")
	clonedAPIConfig.SetHeader("X-Environment", "staging")
	clonedAPIConfig.SetTimeout(10000)

	fmt.Println("\nCloned API Config:", clonedAPIConfig.GetSummary())
	fmt.Println("Cloned Headers:", clonedAPIConfig.GetHeaders())
	fmt.Println("✅ Original headers unchanged!")

	// Example 3: Deep Cloning with Nested Objects
	fmt.Println("\n\n📋 EXAMPLE 3: Deep Cloning with Nested Configurations")
	fmt.Println("═══════════════════════════════════════════════════════════")

	features := map[string]bool{
		"featureA": true,
		"featureB": true,
	}
	appConfig := NewAppConfig(
		"development", true, "debug", features,
		defaultDbConfig, apiConfig,
	)

	fmt.Println("\nOriginal App Config:", appConfig.GetSummary())
	fmt.Println("Original DB Config:", appConfig.GetDatabaseConfig().GetSummary())

	clonedAppConfig := appConfig.Clone().(*AppConfig)
	clonedAppConfig.SetEnvironment("production")
	clonedAppConfig.SetDebug(false)
	clonedAppConfig.GetDatabaseConfig().SetHost("prod-db.example.com")
	clonedAppConfig.GetDatabaseConfig().SetSSL(true)

	fmt.Println("\nCloned App Config:", clonedAppConfig.GetSummary())
	fmt.Println("Cloned DB Config:", clonedAppConfig.GetDatabaseConfig().GetSummary())
	fmt.Println("Original DB Config:", appConfig.GetDatabaseConfig().GetSummary())
	fmt.Println("✅ Nested objects are deeply cloned!")

	// Example 4: Using Prototype Registry
	fmt.Println("\n\n📋 EXAMPLE 4: Using Prototype Registry")
	fmt.Println("═══════════════════════════════════════════════════════════")

	registry := NewPrototypeRegistry()
	factory := NewConfigurationFactory(registry)

	fmt.Println("\nRegistered prototypes:", registry.GetKeys())

	// Clone configurations from registry
	devDbConfig := factory.GetDatabaseConfig("dev")
	prodDbConfig := factory.GetDatabaseConfig("prod")

	if devDbConfig != nil {
		fmt.Println("\n✅ Dev DB Config:", devDbConfig.GetSummary())
	}

	if prodDbConfig != nil {
		fmt.Println("✅ Prod DB Config:", prodDbConfig.GetSummary())
	}

	// Example 5: Customizing Cloned Configurations
	fmt.Println("\n\n📋 EXAMPLE 5: Customizing Cloned Configurations")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Get base configuration
	baseConfig := factory.GetDatabaseConfig("dev")
	if baseConfig != nil {
		// Create staging configuration by cloning and customizing
		stagingConfig := baseConfig.Clone().(*DatabaseConfig)
		stagingConfig.SetHost("staging-db.example.com")
		stagingConfig.SetDatabase("myapp_staging")
		stagingConfig.SetMaxConnections(20)
		stagingConfig.SetPoolSize(10)

		fmt.Println("\nBase (Dev):", baseConfig.GetSummary())
		fmt.Println("Customized (Staging):", stagingConfig.GetSummary())
		fmt.Println("✅ Base configuration unchanged!")
	}

	// Example 6: Multiple Clones from Same Prototype
	fmt.Println("\n\n📋 EXAMPLE 6: Multiple Clones from Same Prototype")
	fmt.Println("═══════════════════════════════════════════════════════════")

	template := factory.GetAPIConfig("dev")
	if template != nil {
		// Create multiple API clients with different configurations
		client1 := template.Clone().(*APIClientConfig)
		client1.SetBaseURL("https://api-service1.example.com")
		client1.SetHeader("X-Service", "service1")

		client2 := template.Clone().(*APIClientConfig)
		client2.SetBaseURL("https://api-service2.example.com")
		client2.SetHeader("X-Service", "service2")
		client2.SetTimeout(15000)

		client3 := template.Clone().(*APIClientConfig)
		client3.SetBaseURL("https://api-service3.example.com")
		client3.SetHeader("X-Service", "service3")
		client3.SetRetries(5)

		fmt.Println("\nTemplate:", template.GetSummary())
		fmt.Println("Client 1:", client1.GetSummary())
		fmt.Println("Client 2:", client2.GetSummary())
		fmt.Println("Client 3:", client3.GetSummary())
		fmt.Println("✅ All cloned from same template!")
	}

	// Example 7: Real-World Scenario - Environment-Specific Configs
	fmt.Println("\n\n📋 EXAMPLE 7: Real-World Scenario - Environment Setup")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Simulate setting up configurations for different environments
	environments := []string{"dev", "staging", "prod"}

	for _, env := range environments {
		envKey := env
		if env == "staging" {
			envKey = "dev" // Use dev as base for staging
		}

		appConfig := factory.GetAppConfig(envKey)
		if appConfig != nil {
			customized := appConfig.Clone().(*AppConfig)

			if env == "staging" {
				customized.SetEnvironment("staging")
				customized.GetDatabaseConfig().SetHost("staging-db.example.com")
				customized.GetDatabaseConfig().SetDatabase("myapp_staging")
			}

			fmt.Printf("\n%s Environment:\n", env)
			fmt.Println("  App Config:", customized.GetSummary())
			fmt.Println("  DB Config:", customized.GetDatabaseConfig().GetSummary())
			fmt.Println("  API Config:", customized.GetAPIConfig().GetSummary())
		}
	}
}

// ConfigurationManager demonstrates real-world usage
type ConfigurationManager struct {
	factory  *ConfigurationFactory
	registry *PrototypeRegistry
}

// NewConfigurationManager creates a new configuration manager
func NewConfigurationManager() *ConfigurationManager {
	registry := NewPrototypeRegistry()
	factory := NewConfigurationFactory(registry)
	return &ConfigurationManager{
		factory:  factory,
		registry: registry,
	}
}

// GetConfigurationForEnvironment gets configuration for a specific environment
func (m *ConfigurationManager) GetConfigurationForEnvironment(env string) *AppConfig {
	envKey := env
	if env == "staging" {
		envKey = "dev"
	}

	baseConfig := m.factory.GetAppConfig(envKey)
	if baseConfig == nil {
		return nil
	}

	config := baseConfig.Clone().(*AppConfig)

	// Customize for staging if needed
	if env == "staging" {
		config.SetEnvironment("staging")
		dbConfig := config.GetDatabaseConfig()
		dbConfig.SetHost("staging-db.example.com")
		dbConfig.SetDatabase("myapp_staging")
	}

	return config
}

