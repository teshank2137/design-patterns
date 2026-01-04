import { Prototype, DatabaseConfig, APIClientConfig, AppConfig } from './Configuration';

/**
 * Prototype Registry
 * Stores frequently used prototypes for quick cloning
 * This is a common pattern in software engineering to cache and reuse configurations
 */
export class PrototypeRegistry {
  private prototypes: Map<string, Prototype> = new Map();

  /**
   * Register a prototype with a key
   */
  register(key: string, prototype: Prototype): void {
    this.prototypes.set(key, prototype);
    console.log(`[Registry] Registered prototype: ${key}`);
  }

  /**
   * Get a cloned instance of a registered prototype
   */
  clone(key: string): Prototype | null {
    const prototype = this.prototypes.get(key);
    if (!prototype) {
      console.error(`[Registry] Prototype not found: ${key}`);
      return null;
    }
    console.log(`[Registry] Cloning prototype: ${key}`);
    return prototype.clone();
  }

  /**
   * Check if a prototype is registered
   */
  has(key: string): boolean {
    return this.prototypes.has(key);
  }

  /**
   * Remove a prototype from registry
   */
  unregister(key: string): boolean {
    const removed = this.prototypes.delete(key);
    if (removed) {
      console.log(`[Registry] Unregistered prototype: ${key}`);
    }
    return removed;
  }

  /**
   * Get all registered keys
   */
  getKeys(): string[] {
    return Array.from(this.prototypes.keys());
  }

  /**
   * Clear all prototypes
   */
  clear(): void {
    this.prototypes.clear();
    console.log('[Registry] Cleared all prototypes');
  }
}

/**
 * Configuration Factory
 * Provides convenient methods to create and register common configurations
 */
export class ConfigurationFactory {
  private registry: PrototypeRegistry;

  constructor(registry: PrototypeRegistry) {
    this.registry = registry;
    this.initializeDefaultConfigs();
  }

  /**
   * Initialize default configurations for common environments
   */
  private initializeDefaultConfigs(): void {
    // Default Database Configurations
    const devDbConfig = new DatabaseConfig(
      'localhost',
      5432,
      'myapp_dev',
      'dev_user',
      'dev_password',
      false,
      30000,
      10,
      5
    );

    const prodDbConfig = new DatabaseConfig(
      'db.production.com',
      5432,
      'myapp_prod',
      'prod_user',
      'prod_password',
      true,
      60000,
      50,
      20
    );

    // Default API Client Configurations
    const devAPIConfig = new APIClientConfig(
      'https://api-dev.example.com',
      5000,
      3,
      new Map([['X-Environment', 'development']]),
      true,
      false,
      3600,
      100
    );

    const prodAPIConfig = new APIClientConfig(
      'https://api.example.com',
      10000,
      5,
      new Map([['X-Environment', 'production']]),
      false,
      true,
      7200,
      1000
    );

    // Default Application Configurations
    const devAppConfig = new AppConfig(
      'development',
      true,
      'debug',
      new Map([
        ['featureA', true],
        ['featureB', true],
        ['featureC', false]
      ]),
      devDbConfig,
      devAPIConfig
    );

    const prodAppConfig = new AppConfig(
      'production',
      false,
      'error',
      new Map([
        ['featureA', true],
        ['featureB', false],
        ['featureC', true]
      ]),
      prodDbConfig,
      prodAPIConfig
    );

    // Register all default configurations
    this.registry.register('db.dev', devDbConfig);
    this.registry.register('db.prod', prodDbConfig);
    this.registry.register('api.dev', devAPIConfig);
    this.registry.register('api.prod', prodAPIConfig);
    this.registry.register('app.dev', devAppConfig);
    this.registry.register('app.prod', prodAppConfig);
  }

  /**
   * Get a cloned database configuration for an environment
   */
  getDatabaseConfig(environment: string): DatabaseConfig | null {
    const key = `db.${environment}`;
    const cloned = this.registry.clone(key);
    return cloned as DatabaseConfig | null;
  }

  /**
   * Get a cloned API client configuration for an environment
   */
  getAPIConfig(environment: string): APIClientConfig | null {
    const key = `api.${environment}`;
    const cloned = this.registry.clone(key);
    return cloned as APIClientConfig | null;
  }

  /**
   * Get a cloned application configuration for an environment
   */
  getAppConfig(environment: string): AppConfig | null {
    const key = `app.${environment}`;
    const cloned = this.registry.clone(key);
    return cloned as AppConfig | null;
  }

  /**
   * Register a custom configuration
   */
  registerConfig(key: string, config: Prototype): void {
    this.registry.register(key, config);
  }
}

