import { DatabaseConnectionManager } from './DatabaseConnectionManager';
import { Logger, LogLevel } from './Logger';
import { CacheManager } from './CacheManager';

/**
 * Example demonstrating the Singleton Pattern
 * 
 * Real-world use cases:
 * - Database connection managers
 * - Loggers
 * - Cache managers
 * - Configuration managers
 * - Service locators
 */

function singletonPatternExample() {
  console.log('╔════════════════════════════════════════════════════════════╗');
  console.log('║     SINGLETON PATTERN - Real-World Examples              ║');
  console.log('╚════════════════════════════════════════════════════════════╝');

  // Example 1: Database Connection Manager
  console.log('\n\n📋 EXAMPLE 1: Database Connection Manager');
  console.log('═══════════════════════════════════════════════════════════');

  // Get singleton instance
  const dbManager1 = DatabaseConnectionManager.getInstance();
  dbManager1.connect('postgresql://localhost:5432/mydb');

  // Try to get another instance - should return the same one
  const dbManager2 = DatabaseConnectionManager.getInstance();
  console.log('\n✅ Same instance?', dbManager1 === dbManager2);
  console.log('✅ Connection string:', dbManager2.getConnectionString());
  console.log('✅ Is connected:', dbManager2.getIsConnected());

  // Example 2: Logger
  console.log('\n\n📋 EXAMPLE 2: Logger Singleton');
  console.log('═══════════════════════════════════════════════════════════');

  // Get logger instance from different parts of the application
  const logger1 = Logger.getInstance();
  logger1.setLogLevel(LogLevel.DEBUG);
  logger1.info('Application started');
  logger1.debug('Debug information', { userId: 123, action: 'login' });

  // Another part of the application gets the same logger
  const logger2 = Logger.getInstance();
  logger2.warn('This is a warning');
  logger2.error('This is an error', { code: 500, message: 'Internal error' });

  console.log('\n✅ Same logger instance?', logger1 === logger2);
  console.log('✅ Log level:', logger2.getLogLevel());
  console.log('✅ Total logs:', logger2.getLogs().length);

  // Example 3: Cache Manager
  console.log('\n\n📋 EXAMPLE 3: Cache Manager Singleton');
  console.log('═══════════════════════════════════════════════════════════');

  const cache1 = CacheManager.getInstance();
  cache1.set('user:123', { id: 123, name: 'John Doe', email: 'john@example.com' }, 5000);
  cache1.set('product:456', { id: 456, name: 'Laptop', price: 999.99 }, 10000);
  cache1.set('config:app', { theme: 'dark', language: 'en' });

  // Another part of the application uses the same cache
  const cache2 = CacheManager.getInstance();
  const user = cache2.get('user:123');
  const product = cache2.get('product:456');
  const config = cache2.get('config:app');

  console.log('\n✅ Same cache instance?', cache1 === cache2);
  console.log('✅ User from cache:', user);
  console.log('✅ Product from cache:', product);
  console.log('✅ Config from cache:', config);
  console.log('✅ Cache size:', cache2.size());
  console.log('✅ Cache keys:', cache2.keys());

  // Example 4: Multiple Access Points
  console.log('\n\n📋 EXAMPLE 4: Multiple Access Points (Same Instance)');
  console.log('═══════════════════════════════════════════════════════════');

  // Simulate different modules accessing the same singleton
  class UserService {
    private logger = Logger.getInstance();
    private cache = CacheManager.getInstance();

    getUser(id: number) {
      this.logger.info(`Fetching user ${id}`);
      
      // Check cache first
      const cached = this.cache.get(`user:${id}`);
      if (cached) {
        this.logger.debug('User found in cache');
        return cached;
      }

      // Simulate database fetch
      const user = { id, name: `User ${id}`, email: `user${id}@example.com` };
      this.cache.set(`user:${id}`, user, 60000);
      this.logger.info(`User ${id} fetched and cached`);
      return user;
    }
  }

  class ProductService {
    private logger = Logger.getInstance();
    private cache = CacheManager.getInstance();

    getProduct(id: number) {
      this.logger.info(`Fetching product ${id}`);
      
      const cached = this.cache.get(`product:${id}`);
      if (cached) {
        this.logger.debug('Product found in cache');
        return cached;
      }

      const product = { id, name: `Product ${id}`, price: 99.99 };
      this.cache.set(`product:${id}`, product, 60000);
      this.logger.info(`Product ${id} fetched and cached`);
      return product;
    }
  }

  const userService = new UserService();
  const productService = new ProductService();

  console.log('\n--- Using services ---');
  const user1 = userService.getUser(1);
  const user2 = userService.getUser(1); // Should be from cache
  const product1 = productService.getProduct(1);

  console.log('\n✅ User 1:', user1);
  console.log('✅ User 2 (cached):', user2);
  console.log('✅ Product 1:', product1);

  // Example 5: Thread Safety Demonstration (Conceptual)
  console.log('\n\n📋 EXAMPLE 5: Singleton Guarantees Single Instance');
  console.log('═══════════════════════════════════════════════════════════');

  // Create multiple references
  const instances = [
    DatabaseConnectionManager.getInstance(),
    DatabaseConnectionManager.getInstance(),
    DatabaseConnectionManager.getInstance(),
    Logger.getInstance(),
    Logger.getInstance(),
    CacheManager.getInstance(),
    CacheManager.getInstance()
  ];

  console.log('\n✅ All DatabaseManager instances are the same?');
  console.log('   Instance 1 === Instance 2:', instances[0] === instances[1]);
  console.log('   Instance 1 === Instance 3:', instances[0] === instances[2]);

  console.log('\n✅ All Logger instances are the same?');
  console.log('   Instance 1 === Instance 2:', instances[3] === instances[4]);

  console.log('\n✅ All CacheManager instances are the same?');
  console.log('   Instance 1 === Instance 2:', instances[5] === instances[6]);

  // Example 6: Real-World Scenario - Application Initialization
  console.log('\n\n📋 EXAMPLE 6: Application Initialization Pattern');
  console.log('═══════════════════════════════════════════════════════════');

  // Simulate application startup
  function initializeApplication() {
    const logger = Logger.getInstance();
    logger.info('Initializing application...');

    const dbManager = DatabaseConnectionManager.getInstance();
    dbManager.connect('postgresql://localhost:5432/myapp');
    logger.info('Database connected');

    const cache = CacheManager.getInstance();
    cache.setDefaultTTL(3600000); // 1 hour
    logger.info('Cache initialized');

    logger.info('Application initialized successfully');
  }

  initializeApplication();

  // Example 7: Configuration Access Pattern
  console.log('\n\n📋 EXAMPLE 7: Shared State Across Application');
  console.log('═══════════════════════════════════════════════════════════');

  // Different parts of the application can share state through singletons
  const sharedLogger = Logger.getInstance();
  const sharedCache = CacheManager.getInstance();

  // Module A
  sharedLogger.info('Module A: Setting shared data');
  sharedCache.set('shared:data', { module: 'A', timestamp: Date.now() });

  // Module B (different part of application)
  sharedLogger.info('Module B: Reading shared data');
  const sharedData = sharedCache.get('shared:data');
  console.log('✅ Shared data:', sharedData);

  // Module C
  sharedLogger.info('Module C: Updating shared data');
  sharedCache.set('shared:data', { ...sharedData, module: 'C', updated: Date.now() });

  const updatedData = sharedCache.get('shared:data');
  console.log('✅ Updated shared data:', updatedData);
}

/**
 * Real-world usage example: Application Service
 */
export class ApplicationService {
  private dbManager: DatabaseConnectionManager;
  private logger: Logger;
  private cache: CacheManager;

  constructor() {
    // All services use the same singleton instances
    this.dbManager = DatabaseConnectionManager.getInstance();
    this.logger = Logger.getInstance();
    this.cache = CacheManager.getInstance();
  }

  async processRequest(requestId: string) {
    this.logger.info(`Processing request: ${requestId}`);

    // Check cache
    const cached = this.cache.get(`request:${requestId}`);
    if (cached) {
      this.logger.debug('Request found in cache');
      return cached;
    }

    // Process request
    const result = { requestId, status: 'processed', timestamp: Date.now() };
    
    // Cache result
    this.cache.set(`request:${requestId}`, result, 300000); // 5 minutes
    
    this.logger.info(`Request ${requestId} processed and cached`);
    return result;
  }
}

// Run the example if this file is executed directly
declare const require: any;
declare const module: any;
if (typeof require !== 'undefined' && require.main === module) {
  singletonPatternExample();
}

