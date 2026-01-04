/**
 * Cache Manager (Singleton)
 * 
 * Real-world use case: Application-level caching
 * Ensures a single cache instance is shared across the application
 * Used in libraries like node-cache, memory-cache, Redis clients
 */
export class CacheManager {
  private static instance: CacheManager | null = null;
  private cache: Map<string, { value: any; expiry: number }> = new Map();
  private defaultTTL: number = 3600000; // 1 hour in milliseconds

  /**
   * Private constructor prevents direct instantiation
   */
  private constructor() {
    console.log('[CacheManager] Instance created');
    // Start cleanup interval
    this.startCleanupInterval();
  }

  /**
   * Get the singleton instance
   */
  public static getInstance(): CacheManager {
    if (CacheManager.instance === null) {
      CacheManager.instance = new CacheManager();
    }
    return CacheManager.instance;
  }

  /**
   * Set a value in cache
   */
  public set(key: string, value: any, ttl?: number): void {
    const expiry = Date.now() + (ttl || this.defaultTTL);
    this.cache.set(key, { value, expiry });
    console.log(`[CacheManager] Set key: ${key} (expires in ${ttl || this.defaultTTL}ms)`);
  }

  /**
   * Get a value from cache
   */
  public get<T = any>(key: string): T | null {
    const item = this.cache.get(key);
    
    if (!item) {
      console.log(`[CacheManager] Cache miss: ${key}`);
      return null;
    }

    // Check if expired
    if (Date.now() > item.expiry) {
      this.cache.delete(key);
      console.log(`[CacheManager] Cache expired: ${key}`);
      return null;
    }

    console.log(`[CacheManager] Cache hit: ${key}`);
    return item.value as T;
  }

  /**
   * Check if key exists in cache
   */
  public has(key: string): boolean {
    const item = this.cache.get(key);
    if (!item) {
      return false;
    }
    
    // Check if expired
    if (Date.now() > item.expiry) {
      this.cache.delete(key);
      return false;
    }

    return true;
  }

  /**
   * Delete a key from cache
   */
  public delete(key: string): boolean {
    const deleted = this.cache.delete(key);
    if (deleted) {
      console.log(`[CacheManager] Deleted key: ${key}`);
    }
    return deleted;
  }

  /**
   * Clear all cache
   */
  public clear(): void {
    this.cache.clear();
    console.log('[CacheManager] Cache cleared');
  }

  /**
   * Get cache size
   */
  public size(): number {
    return this.cache.size;
  }

  /**
   * Get all keys
   */
  public keys(): string[] {
    return Array.from(this.cache.keys());
  }

  /**
   * Set default TTL
   */
  public setDefaultTTL(ttl: number): void {
    this.defaultTTL = ttl;
    console.log(`[CacheManager] Default TTL set to: ${ttl}ms`);
  }

  /**
   * Start cleanup interval to remove expired entries
   */
  private startCleanupInterval(): void {
    setInterval(() => {
      const now = Date.now();
      let cleaned = 0;
      
      for (const [key, item] of this.cache.entries()) {
        if (now > item.expiry) {
          this.cache.delete(key);
          cleaned++;
        }
      }

      if (cleaned > 0) {
        console.log(`[CacheManager] Cleaned up ${cleaned} expired entries`);
      }
    }, 60000); // Run every minute
  }
}

