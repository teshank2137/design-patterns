/**
 * Prototype Interface
 * Defines the clone method that all prototypes must implement
 */
export interface Prototype {
  clone(): Prototype;
}

/**
 * Database Configuration
 * Represents database connection settings
 * This is a common use case in software engineering where you need to
 * clone default configurations for different environments
 */
export class DatabaseConfig implements Prototype {
  private host: string;
  private port: number;
  private database: string;
  private username: string;
  private password: string;
  private ssl: boolean;
  private connectionTimeout: number;
  private maxConnections: number;
  private poolSize: number;

  constructor(
    host: string = 'localhost',
    port: number = 5432,
    database: string = '',
    username: string = '',
    password: string = '',
    ssl: boolean = false,
    connectionTimeout: number = 30000,
    maxConnections: number = 10,
    poolSize: number = 5
  ) {
    this.host = host;
    this.port = port;
    this.database = database;
    this.username = username;
    this.password = password;
    this.ssl = ssl;
    this.connectionTimeout = connectionTimeout;
    this.maxConnections = maxConnections;
    this.poolSize = poolSize;
  }

  // Getters
  getHost(): string {
    return this.host;
  }

  getPort(): number {
    return this.port;
  }

  getDatabase(): string {
    return this.database;
  }

  getUsername(): string {
    return this.username;
  }

  getPassword(): string {
    return this.password;
  }

  getSSL(): boolean {
    return this.ssl;
  }

  getConnectionTimeout(): number {
    return this.connectionTimeout;
  }

  getMaxConnections(): number {
    return this.maxConnections;
  }

  getPoolSize(): number {
    return this.poolSize;
  }

  // Setters
  setHost(host: string): void {
    this.host = host;
  }

  setPort(port: number): void {
    this.port = port;
  }

  setDatabase(database: string): void {
    this.database = database;
  }

  setUsername(username: string): void {
    this.username = username;
  }

  setPassword(password: string): void {
    this.password = password;
  }

  setSSL(ssl: boolean): void {
    this.ssl = ssl;
  }

  setConnectionTimeout(timeout: number): void {
    this.connectionTimeout = timeout;
  }

  setMaxConnections(max: number): void {
    this.maxConnections = max;
  }

  setPoolSize(size: number): void {
    this.poolSize = size;
  }

  /**
   * Clone method - creates a deep copy of the configuration
   * This is the core of the Prototype pattern
   */
  clone(): DatabaseConfig {
    const cloned = new DatabaseConfig();
    cloned.host = this.host;
    cloned.port = this.port;
    cloned.database = this.database;
    cloned.username = this.username;
    cloned.password = this.password;
    cloned.ssl = this.ssl;
    cloned.connectionTimeout = this.connectionTimeout;
    cloned.maxConnections = this.maxConnections;
    cloned.poolSize = this.poolSize;
    return cloned;
  }

  /**
   * Get connection string
   */
  getConnectionString(): string {
    const protocol = this.ssl ? 'postgresql+ssl' : 'postgresql';
    return `${protocol}://${this.username}:${this.password}@${this.host}:${this.port}/${this.database}`;
  }

  /**
   * Get configuration summary
   */
  getSummary(): string {
    return `DatabaseConfig(host=${this.host}, port=${this.port}, db=${this.database}, ssl=${this.ssl})`;
  }
}

/**
 * API Client Configuration
 * Represents API client settings (timeouts, retries, headers, etc.)
 * Another common use case where configurations are cloned and customized
 */
export class APIClientConfig implements Prototype {
  private baseURL: string;
  private timeout: number;
  private retries: number;
  private headers: Map<string, string>;
  private enableLogging: boolean;
  private enableCaching: boolean;
  private cacheTTL: number;
  private rateLimit: number;

  constructor(
    baseURL: string = '',
    timeout: number = 5000,
    retries: number = 3,
    headers: Map<string, string> = new Map(),
    enableLogging: boolean = false,
    enableCaching: boolean = false,
    cacheTTL: number = 3600,
    rateLimit: number = 100
  ) {
    this.baseURL = baseURL;
    this.timeout = timeout;
    this.retries = retries;
    this.headers = new Map(headers);
    this.enableLogging = enableLogging;
    this.enableCaching = enableCaching;
    this.cacheTTL = cacheTTL;
    this.rateLimit = rateLimit;
  }

  // Getters
  getBaseURL(): string {
    return this.baseURL;
  }

  getTimeout(): number {
    return this.timeout;
  }

  getRetries(): number {
    return this.retries;
  }

  getHeaders(): Map<string, string> {
    return new Map(this.headers);
  }

  getEnableLogging(): boolean {
    return this.enableLogging;
  }

  getEnableCaching(): boolean {
    return this.enableCaching;
  }

  getCacheTTL(): number {
    return this.cacheTTL;
  }

  getRateLimit(): number {
    return this.rateLimit;
  }

  // Setters
  setBaseURL(url: string): void {
    this.baseURL = url;
  }

  setTimeout(timeout: number): void {
    this.timeout = timeout;
  }

  setRetries(retries: number): void {
    this.retries = retries;
  }

  setHeader(key: string, value: string): void {
    this.headers.set(key, value);
  }

  setEnableLogging(enabled: boolean): void {
    this.enableLogging = enabled;
  }

  setEnableCaching(enabled: boolean): void {
    this.enableCaching = enabled;
  }

  setCacheTTL(ttl: number): void {
    this.cacheTTL = ttl;
  }

  setRateLimit(limit: number): void {
    this.rateLimit = limit;
  }

  /**
   * Clone method - creates a deep copy including nested objects
   */
  clone(): APIClientConfig {
    const cloned = new APIClientConfig();
    cloned.baseURL = this.baseURL;
    cloned.timeout = this.timeout;
    cloned.retries = this.retries;
    cloned.headers = new Map(this.headers); // Deep copy of Map
    cloned.enableLogging = this.enableLogging;
    cloned.enableCaching = this.enableCaching;
    cloned.cacheTTL = this.cacheTTL;
    cloned.rateLimit = this.rateLimit;
    return cloned;
  }

  /**
   * Get configuration summary
   */
  getSummary(): string {
    return `APIClientConfig(url=${this.baseURL}, timeout=${this.timeout}ms, retries=${this.retries})`;
  }
}

/**
 * Application Configuration
 * Represents application-wide settings
 */
export class AppConfig implements Prototype {
  private environment: string;
  private debug: boolean;
  private logLevel: string;
  private features: Map<string, boolean>;
  private databaseConfig: DatabaseConfig;
  private apiConfig: APIClientConfig;

  constructor(
    environment: string = 'development',
    debug: boolean = false,
    logLevel: string = 'info',
    features: Map<string, boolean> = new Map(),
    databaseConfig?: DatabaseConfig,
    apiConfig?: APIClientConfig
  ) {
    this.environment = environment;
    this.debug = debug;
    this.logLevel = logLevel;
    this.features = new Map(features);
    this.databaseConfig = databaseConfig || new DatabaseConfig();
    this.apiConfig = apiConfig || new APIClientConfig();
  }

  // Getters
  getEnvironment(): string {
    return this.environment;
  }

  getDebug(): boolean {
    return this.debug;
  }

  getLogLevel(): string {
    return this.logLevel;
  }

  getFeatures(): Map<string, boolean> {
    return new Map(this.features);
  }

  getDatabaseConfig(): DatabaseConfig {
    return this.databaseConfig;
  }

  getAPIConfig(): APIClientConfig {
    return this.apiConfig;
  }

  // Setters
  setEnvironment(env: string): void {
    this.environment = env;
  }

  setDebug(debug: boolean): void {
    this.debug = debug;
  }

  setLogLevel(level: string): void {
    this.logLevel = level;
  }

  setFeature(name: string, enabled: boolean): void {
    this.features.set(name, enabled);
  }

  setDatabaseConfig(config: DatabaseConfig): void {
    this.databaseConfig = config;
  }

  setAPIConfig(config: APIClientConfig): void {
    this.apiConfig = config;
  }

  /**
   * Clone method - creates a deep copy including nested configurations
   */
  clone(): AppConfig {
    const cloned = new AppConfig();
    cloned.environment = this.environment;
    cloned.debug = this.debug;
    cloned.logLevel = this.logLevel;
    cloned.features = new Map(this.features); // Deep copy of Map
    cloned.databaseConfig = this.databaseConfig.clone(); // Clone nested object
    cloned.apiConfig = this.apiConfig.clone(); // Clone nested object
    return cloned;
  }

  /**
   * Get configuration summary
   */
  getSummary(): string {
    return `AppConfig(env=${this.environment}, debug=${this.debug}, logLevel=${this.logLevel})`;
  }
}

