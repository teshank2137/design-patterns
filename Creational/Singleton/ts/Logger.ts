/**
 * Logger (Singleton)
 * 
 * Real-world use case: Application logging
 * Ensures all parts of the application use the same logger instance
 * Used in libraries like Winston, Pino, Bunyan
 */
export enum LogLevel {
  DEBUG = 'DEBUG',
  INFO = 'INFO',
  WARN = 'WARN',
  ERROR = 'ERROR'
}

export class Logger {
  private static instance: Logger | null = null;
  private logLevel: LogLevel = LogLevel.INFO;
  private logs: string[] = [];
  private maxLogs: number = 1000;
  private enableConsole: boolean = true;
  private enableFile: boolean = false;

  /**
   * Private constructor prevents direct instantiation
   */
  private constructor() {
    console.log('[Logger] Instance created');
  }

  /**
   * Get the singleton instance
   */
  public static getInstance(): Logger {
    if (Logger.instance === null) {
      Logger.instance = new Logger();
    }
    return Logger.instance;
  }

  /**
   * Set log level
   */
  public setLogLevel(level: LogLevel): void {
    this.logLevel = level;
    console.log(`[Logger] Log level set to: ${level}`);
  }

  /**
   * Get log level
   */
  public getLogLevel(): LogLevel {
    return this.logLevel;
  }

  /**
   * Log a message
   */
  private log(level: LogLevel, message: string, ...args: any[]): void {
    const timestamp = new Date().toISOString();
    const logMessage = `[${timestamp}] [${level}] ${message}`;
    const fullMessage = args.length > 0 
      ? `${logMessage} ${args.map(arg => JSON.stringify(arg)).join(' ')}`
      : logMessage;

    // Add to logs array
    this.logs.push(fullMessage);
    if (this.logs.length > this.maxLogs) {
      this.logs.shift(); // Remove oldest log
    }

    // Output to console if enabled
    if (this.enableConsole) {
      switch (level) {
        case LogLevel.DEBUG:
          console.debug(fullMessage);
          break;
        case LogLevel.INFO:
          console.log(fullMessage);
          break;
        case LogLevel.WARN:
          console.warn(fullMessage);
          break;
        case LogLevel.ERROR:
          console.error(fullMessage);
          break;
      }
    }

    // Write to file if enabled
    if (this.enableFile) {
      // File writing logic would go here
    }
  }

  /**
   * Debug log
   */
  public debug(message: string, ...args: any[]): void {
    if (this.shouldLog(LogLevel.DEBUG)) {
      this.log(LogLevel.DEBUG, message, ...args);
    }
  }

  /**
   * Info log
   */
  public info(message: string, ...args: any[]): void {
    if (this.shouldLog(LogLevel.INFO)) {
      this.log(LogLevel.INFO, message, ...args);
    }
  }

  /**
   * Warn log
   */
  public warn(message: string, ...args: any[]): void {
    if (this.shouldLog(LogLevel.WARN)) {
      this.log(LogLevel.WARN, message, ...args);
    }
  }

  /**
   * Error log
   */
  public error(message: string, ...args: any[]): void {
    if (this.shouldLog(LogLevel.ERROR)) {
      this.log(LogLevel.ERROR, message, ...args);
    }
  }

  /**
   * Check if should log based on log level
   */
  private shouldLog(level: LogLevel): boolean {
    const levels = [LogLevel.DEBUG, LogLevel.INFO, LogLevel.WARN, LogLevel.ERROR];
    const currentLevelIndex = levels.indexOf(this.logLevel);
    const messageLevelIndex = levels.indexOf(level);
    return messageLevelIndex >= currentLevelIndex;
  }

  /**
   * Get all logs
   */
  public getLogs(): string[] {
    return [...this.logs]; // Return a copy
  }

  /**
   * Clear logs
   */
  public clearLogs(): void {
    this.logs = [];
    console.log('[Logger] Logs cleared');
  }

  /**
   * Enable/disable console output
   */
  public setConsoleOutput(enabled: boolean): void {
    this.enableConsole = enabled;
  }

  /**
   * Enable/disable file output
   */
  public setFileOutput(enabled: boolean): void {
    this.enableFile = enabled;
  }
}

