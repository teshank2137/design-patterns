import { DatabaseConfig, APIClientConfig, AppConfig } from './Configuration';
import { PrototypeRegistry, ConfigurationFactory } from './PrototypeRegistry';

/**
 * Example demonstrating the Prototype Pattern
 * 
 * Real-world use case: Configuration Objects
 * - Clone default configurations for different environments
 * - Customize configurations without modifying originals
 * - Cache frequently used configurations
 * 
 * Used in frameworks like:
 * - Spring Boot (Java)
 * - Django (Python)
 * - Express.js (Node.js)
 * - Laravel (PHP)
 */

function prototypePatternExample() {
  console.log('╔════════════════════════════════════════════════════════════╗');
  console.log('║     PROTOTYPE PATTERN - Configuration Example            ║');
  console.log('╚════════════════════════════════════════════════════════════╝');

  // Example 1: Basic Cloning
  console.log('\n\n📋 EXAMPLE 1: Basic Cloning');
  console.log('═══════════════════════════════════════════════════════════');

  const defaultDbConfig = new DatabaseConfig(
    'localhost',
    5432,
    'myapp',
    'admin',
    'password',
    false,
    30000,
    10,
    5
  );

  console.log('\nOriginal:', defaultDbConfig.getSummary());

  // Clone the configuration
  const clonedConfig = defaultDbConfig.clone();
  console.log('Cloned:', clonedConfig.getSummary());

  // Modify the cloned configuration
  clonedConfig.setHost('staging.example.com');
  clonedConfig.setDatabase('myapp_staging');
  clonedConfig.setSSL(true);

  console.log('\nAfter modification:');
  console.log('Original:', defaultDbConfig.getSummary());
  console.log('Cloned:', clonedConfig.getSummary());
  console.log('✅ Original remains unchanged!');

  // Example 2: Cloning Complex Objects
  console.log('\n\n📋 EXAMPLE 2: Cloning Complex Objects with Nested Data');
  console.log('═══════════════════════════════════════════════════════════');

  const apiConfig = new APIClientConfig(
    'https://api.example.com',
    5000,
    3,
    new Map([
      ['Authorization', 'Bearer token123'],
      ['Content-Type', 'application/json'],
      ['X-API-Key', 'key123']
    ]),
    true,
    true,
    3600,
    100
  );

  console.log('\nOriginal API Config:', apiConfig.getSummary());
  console.log('Original Headers:', Array.from(apiConfig.getHeaders().entries()));

  const clonedAPIConfig = apiConfig.clone();
  clonedAPIConfig.setBaseURL('https://api-staging.example.com');
  clonedAPIConfig.setHeader('X-Environment', 'staging');
  clonedAPIConfig.setTimeout(10000);

  console.log('\nCloned API Config:', clonedAPIConfig.getSummary());
  console.log('Cloned Headers:', Array.from(clonedAPIConfig.getHeaders().entries()));
  console.log('✅ Original headers unchanged!');

  // Example 3: Deep Cloning with Nested Objects
  console.log('\n\n📋 EXAMPLE 3: Deep Cloning with Nested Configurations');
  console.log('═══════════════════════════════════════════════════════════');

  const appConfig = new AppConfig(
    'development',
    true,
    'debug',
    new Map([
      ['featureA', true],
      ['featureB', true]
    ]),
    defaultDbConfig,
    apiConfig
  );

  console.log('\nOriginal App Config:', appConfig.getSummary());
  console.log('Original DB Config:', appConfig.getDatabaseConfig().getSummary());

  const clonedAppConfig = appConfig.clone();
  clonedAppConfig.setEnvironment('production');
  clonedAppConfig.setDebug(false);
  clonedAppConfig.getDatabaseConfig().setHost('prod-db.example.com');
  clonedAppConfig.getDatabaseConfig().setSSL(true);

  console.log('\nCloned App Config:', clonedAppConfig.getSummary());
  console.log('Cloned DB Config:', clonedAppConfig.getDatabaseConfig().getSummary());
  console.log('Original DB Config:', appConfig.getDatabaseConfig().getSummary());
  console.log('✅ Nested objects are deeply cloned!');

  // Example 4: Using Prototype Registry
  console.log('\n\n📋 EXAMPLE 4: Using Prototype Registry');
  console.log('═══════════════════════════════════════════════════════════');

  const registry = new PrototypeRegistry();
  const factory = new ConfigurationFactory(registry);

  console.log('\nRegistered prototypes:', registry.getKeys());

  // Clone configurations from registry
  const devDbConfig = factory.getDatabaseConfig('dev');
  const prodDbConfig = factory.getDatabaseConfig('prod');

  if (devDbConfig) {
    console.log('\n✅ Dev DB Config:', devDbConfig.getSummary());
  }

  if (prodDbConfig) {
    console.log('✅ Prod DB Config:', prodDbConfig.getSummary());
  }

  // Example 5: Customizing Cloned Configurations
  console.log('\n\n📋 EXAMPLE 5: Customizing Cloned Configurations');
  console.log('═══════════════════════════════════════════════════════════');

  // Get base configuration
  const baseConfig = factory.getDatabaseConfig('dev');
  if (baseConfig) {
    // Create staging configuration by cloning and customizing
    const stagingConfig = baseConfig.clone();
    stagingConfig.setHost('staging-db.example.com');
    stagingConfig.setDatabase('myapp_staging');
    stagingConfig.setMaxConnections(20);
    stagingConfig.setPoolSize(10);

    console.log('\nBase (Dev):', baseConfig.getSummary());
    console.log('Customized (Staging):', stagingConfig.getSummary());
    console.log('✅ Base configuration unchanged!');
  }

  // Example 6: Multiple Clones from Same Prototype
  console.log('\n\n📋 EXAMPLE 6: Multiple Clones from Same Prototype');
  console.log('═══════════════════════════════════════════════════════════');

  const template = factory.getAPIConfig('dev');
  if (template) {
    // Create multiple API clients with different configurations
    const client1 = template.clone();
    client1.setBaseURL('https://api-service1.example.com');
    client1.setHeader('X-Service', 'service1');

    const client2 = template.clone();
    client2.setBaseURL('https://api-service2.example.com');
    client2.setHeader('X-Service', 'service2');
    client2.setTimeout(15000);

    const client3 = template.clone();
    client3.setBaseURL('https://api-service3.example.com');
    client3.setHeader('X-Service', 'service3');
    client3.setRetries(5);

    console.log('\nTemplate:', template.getSummary());
    console.log('Client 1:', client1.getSummary());
    console.log('Client 2:', client2.getSummary());
    console.log('Client 3:', client3.getSummary());
    console.log('✅ All cloned from same template!');
  }

  // Example 7: Real-World Scenario - Environment-Specific Configs
  console.log('\n\n📋 EXAMPLE 7: Real-World Scenario - Environment Setup');
  console.log('═══════════════════════════════════════════════════════════');

  // Simulate setting up configurations for different environments
  const environments = ['dev', 'staging', 'prod'];

  for (const env of environments) {
    const appConfig = factory.getAppConfig(env === 'staging' ? 'dev' : env);
    if (appConfig) {
      const customized = appConfig.clone();
      
      if (env === 'staging') {
        customized.setEnvironment('staging');
        customized.getDatabaseConfig().setHost('staging-db.example.com');
        customized.getDatabaseConfig().setDatabase('myapp_staging');
      }

      console.log(`\n${env.toUpperCase()} Environment:`);
      console.log('  App Config:', customized.getSummary());
      console.log('  DB Config:', customized.getDatabaseConfig().getSummary());
      console.log('  API Config:', customized.getAPIConfig().getSummary());
    }
  }
}

/**
 * Real-world usage example: Configuration Manager
 * This shows how the Prototype pattern is used in actual applications
 */
export class ConfigurationManager {
  private factory: ConfigurationFactory;
  private registry: PrototypeRegistry;

  constructor() {
    this.registry = new PrototypeRegistry();
    this.factory = new ConfigurationFactory(this.registry);
  }

  /**
   * Get configuration for a specific environment
   */
  getConfigurationForEnvironment(env: 'dev' | 'staging' | 'prod'): AppConfig | null {
    const baseConfig = this.factory.getAppConfig(env === 'staging' ? 'dev' : env);
    if (!baseConfig) {
      return null;
    }

    const config = baseConfig.clone();

    // Customize for staging if needed
    if (env === 'staging') {
      config.setEnvironment('staging');
      const dbConfig = config.getDatabaseConfig();
      dbConfig.setHost('staging-db.example.com');
      dbConfig.setDatabase('myapp_staging');
    }

    return config;
  }

  /**
   * Create a custom configuration based on a template
   */
  createCustomConfig(templateKey: string, customizations: {
    database?: Partial<DatabaseConfig>;
    api?: Partial<APIClientConfig>;
    app?: Partial<AppConfig>;
  }): AppConfig | null {
    const template = this.registry.clone(templateKey) as AppConfig;
    if (!template) {
      return null;
    }

    const config = template.clone();

    // Apply customizations
    if (customizations.database) {
      const dbConfig = config.getDatabaseConfig();
      if (customizations.database.getHost) {
        dbConfig.setHost(customizations.database.getHost());
      }
      // Add more customization logic...
    }

    return config;
  }
}

// Run the example if this file is executed directly
declare const require: any;
declare const module: any;
if (typeof require !== 'undefined' && require.main === module) {
  prototypePatternExample();
}

