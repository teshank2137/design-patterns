/**
 * Database Connection Manager (Singleton)
 * 
 * Real-world use case: Managing database connections in applications
 * Ensures only one connection pool/manager exists throughout the application
 * Used in frameworks like Sequelize, TypeORM, Prisma
 */
export class DatabaseConnectionManager {
  private static instance: DatabaseConnectionManager | null = null;
  private connections: Map<string, any> = new Map();
  private isConnected: boolean = false;
  private connectionString: string = '';

  /**
   * Private constructor prevents direct instantiation
   */
  private constructor() {
    console.log('[DatabaseManager] Instance created');
  }

  /**
   * Get the singleton instance
   * Lazy initialization - creates instance only when first accessed
   */
  public static getInstance(): DatabaseConnectionManager {
    if (DatabaseConnectionManager.instance === null) {
      DatabaseConnectionManager.instance = new DatabaseConnectionManager();
    }
    return DatabaseConnectionManager.instance;
  }

  /**
   * Connect to the database
   */
  public connect(connectionString: string): void {
    if (this.isConnected) {
      console.log('[DatabaseManager] Already connected');
      return;
    }

    this.connectionString = connectionString;
    this.isConnected = true;
    console.log(`[DatabaseManager] Connected to: ${connectionString}`);
  }

  /**
   * Disconnect from the database
   */
  public disconnect(): void {
    if (!this.isConnected) {
      console.log('[DatabaseManager] Not connected');
      return;
    }

    this.connections.clear();
    this.isConnected = false;
    this.connectionString = '';
    console.log('[DatabaseManager] Disconnected');
  }

  /**
   * Get a connection by name
   */
  public getConnection(name: string): any {
    return this.connections.get(name);
  }

  /**
   * Add a connection
   */
  public addConnection(name: string, connection: any): void {
    this.connections.set(name, connection);
    console.log(`[DatabaseManager] Added connection: ${name}`);
  }

  /**
   * Check if connected
   */
  public getIsConnected(): boolean {
    return this.isConnected;
  }

  /**
   * Get connection string
   */
  public getConnectionString(): string {
    return this.connectionString;
  }

  /**
   * Get connection count
   */
  public getConnectionCount(): number {
    return this.connections.size;
  }
}

