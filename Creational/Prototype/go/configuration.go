package main

import "fmt"

/**
 * Prototype Interface
 * Defines the clone method that all prototypes must implement
 */
type Prototype interface {
	Clone() Prototype
}

/**
 * Database Configuration
 * Represents database connection settings
 * This is a common use case in software engineering where you need to
 * clone default configurations for different environments
 */
type DatabaseConfig struct {
	host              string
	port              int
	database          string
	username          string
	password          string
	ssl               bool
	connectionTimeout int
	maxConnections    int
	poolSize          int
}

// NewDatabaseConfig creates a new database configuration
func NewDatabaseConfig(host string, port int, database, username, password string, ssl bool, connectionTimeout, maxConnections, poolSize int) *DatabaseConfig {
	return &DatabaseConfig{
		host:              host,
		port:              port,
		database:          database,
		username:          username,
		password:          password,
		ssl:               ssl,
		connectionTimeout: connectionTimeout,
		maxConnections:    maxConnections,
		poolSize:          poolSize,
	}

}

// DefaultDatabaseConfig creates a default database configuration
func DefaultDatabaseConfig() *DatabaseConfig {
	return NewDatabaseConfig("localhost", 5432, "", "", "", false, 30000, 10, 5)
}

// Getters
func (d *DatabaseConfig) GetHost() string {
	return d.host
}

func (d *DatabaseConfig) GetPort() int {
	return d.port
}

func (d *DatabaseConfig) GetDatabase() string {
	return d.database
}

func (d *DatabaseConfig) GetUsername() string {
	return d.username
}

func (d *DatabaseConfig) GetPassword() string {
	return d.password
}

func (d *DatabaseConfig) GetSSL() bool {
	return d.ssl
}

func (d *DatabaseConfig) GetConnectionTimeout() int {
	return d.connectionTimeout
}

func (d *DatabaseConfig) GetMaxConnections() int {
	return d.maxConnections
}

func (d *DatabaseConfig) GetPoolSize() int {
	return d.poolSize
}

// Setters
func (d *DatabaseConfig) SetHost(host string) {
	d.host = host
}

func (d *DatabaseConfig) SetPort(port int) {
	d.port = port
}

func (d *DatabaseConfig) SetDatabase(database string) {
	d.database = database
}

func (d *DatabaseConfig) SetUsername(username string) {
	d.username = username
}

func (d *DatabaseConfig) SetPassword(password string) {
	d.password = password
}

func (d *DatabaseConfig) SetSSL(ssl bool) {
	d.ssl = ssl
}

func (d *DatabaseConfig) SetConnectionTimeout(timeout int) {
	d.connectionTimeout = timeout
}

func (d *DatabaseConfig) SetMaxConnections(max int) {
	d.maxConnections = max
}

func (d *DatabaseConfig) SetPoolSize(size int) {
	d.poolSize = size
}

// Clone method - creates a deep copy of the configuration
// This is the core of the Prototype pattern
func (d *DatabaseConfig) Clone() Prototype {
	return &DatabaseConfig{
		host:              d.host,
		port:              d.port,
		database:          d.database,
		username:          d.username,
		password:          d.password,
		ssl:               d.ssl,
		connectionTimeout: d.connectionTimeout,
		maxConnections:    d.maxConnections,
		poolSize:          d.poolSize,
	}
}

// GetConnectionString returns the connection string
func (d *DatabaseConfig) GetConnectionString() string {
	protocol := "postgresql"
	if d.ssl {
		protocol = "postgresql+ssl"
	}
	return fmt.Sprintf("%s://%s:%s@%s:%d/%s", protocol, d.username, d.password, d.host, d.port, d.database)
}

// GetSummary returns a configuration summary
func (d *DatabaseConfig) GetSummary() string {
	return fmt.Sprintf("DatabaseConfig(host=%s, port=%d, db=%s, ssl=%v)", d.host, d.port, d.database, d.ssl)
}

/**
 * API Client Configuration
 * Represents API client settings (timeouts, retries, headers, etc.)
 */
type APIClientConfig struct {
	baseURL       string
	timeout       int
	retries       int
	headers       map[string]string
	enableLogging bool
	enableCaching bool
	cacheTTL      int
	rateLimit     int
}

// NewAPIClientConfig creates a new API client configuration
func NewAPIClientConfig(baseURL string, timeout, retries int, headers map[string]string, enableLogging, enableCaching bool, cacheTTL, rateLimit int) *APIClientConfig {
	// Deep copy headers map
	headersCopy := make(map[string]string)
	for k, v := range headers {
		headersCopy[k] = v
	}

	return &APIClientConfig{
		baseURL:       baseURL,
		timeout:       timeout,
		retries:       retries,
		headers:       headersCopy,
		enableLogging: enableLogging,
		enableCaching: enableCaching,
		cacheTTL:      cacheTTL,
		rateLimit:     rateLimit,
	}
}

// DefaultAPIClientConfig creates a default API client configuration
func DefaultAPIClientConfig() *APIClientConfig {
	return NewAPIClientConfig("", 5000, 3, make(map[string]string), false, false, 3600, 100)
}

// Getters
func (a *APIClientConfig) GetBaseURL() string {
	return a.baseURL
}

func (a *APIClientConfig) GetTimeout() int {
	return a.timeout
}

func (a *APIClientConfig) GetRetries() int {
	return a.retries
}

func (a *APIClientConfig) GetHeaders() map[string]string {
	// Return a copy to prevent external modification
	headersCopy := make(map[string]string)
	for k, v := range a.headers {
		headersCopy[k] = v
	}
	return headersCopy
}

func (a *APIClientConfig) GetEnableLogging() bool {
	return a.enableLogging
}

func (a *APIClientConfig) GetEnableCaching() bool {
	return a.enableCaching
}

func (a *APIClientConfig) GetCacheTTL() int {
	return a.cacheTTL
}

func (a *APIClientConfig) GetRateLimit() int {
	return a.rateLimit
}

// Setters
func (a *APIClientConfig) SetBaseURL(url string) {
	a.baseURL = url
}

func (a *APIClientConfig) SetTimeout(timeout int) {
	a.timeout = timeout
}

func (a *APIClientConfig) SetRetries(retries int) {
	a.retries = retries
}

func (a *APIClientConfig) SetHeader(key, value string) {
	if a.headers == nil {
		a.headers = make(map[string]string)
	}
	a.headers[key] = value
}

func (a *APIClientConfig) SetEnableLogging(enabled bool) {
	a.enableLogging = enabled
}

func (a *APIClientConfig) SetEnableCaching(enabled bool) {
	a.enableCaching = enabled
}

func (a *APIClientConfig) SetCacheTTL(ttl int) {
	a.cacheTTL = ttl
}

func (a *APIClientConfig) SetRateLimit(limit int) {
	a.rateLimit = limit
}

// Clone method - creates a deep copy including nested objects
func (a *APIClientConfig) Clone() Prototype {
	// Deep copy headers map
	headersCopy := make(map[string]string)
	for k, v := range a.headers {
		headersCopy[k] = v
	}

	return &APIClientConfig{
		baseURL:       a.baseURL,
		timeout:       a.timeout,
		retries:       a.retries,
		headers:       headersCopy,
		enableLogging: a.enableLogging,
		enableCaching: a.enableCaching,
		cacheTTL:      a.cacheTTL,
		rateLimit:     a.rateLimit,
	}
}

// GetSummary returns a configuration summary
func (a *APIClientConfig) GetSummary() string {
	return fmt.Sprintf("APIClientConfig(url=%s, timeout=%dms, retries=%d)", a.baseURL, a.timeout, a.retries)
}

/**
 * Application Configuration
 * Represents application-wide settings
 */
type AppConfig struct {
	environment   string
	debug         bool
	logLevel      string
	features      map[string]bool
	databaseConfig *DatabaseConfig
	apiConfig     *APIClientConfig
}

// NewAppConfig creates a new application configuration
func NewAppConfig(environment string, debug bool, logLevel string, features map[string]bool, databaseConfig *DatabaseConfig, apiConfig *APIClientConfig) *AppConfig {
	// Deep copy features map
	featuresCopy := make(map[string]bool)
	for k, v := range features {
		featuresCopy[k] = v
	}

	// Use defaults if nil
	if databaseConfig == nil {
		databaseConfig = DefaultDatabaseConfig()
	}
	if apiConfig == nil {
		apiConfig = DefaultAPIClientConfig()
	}

	return &AppConfig{
		environment:    environment,
		debug:          debug,
		logLevel:       logLevel,
		features:       featuresCopy,
		databaseConfig: databaseConfig,
		apiConfig:      apiConfig,
	}
}

// DefaultAppConfig creates a default application configuration
func DefaultAppConfig() *AppConfig {
	return NewAppConfig("development", false, "info", make(map[string]bool), nil, nil)
}

// Getters
func (a *AppConfig) GetEnvironment() string {
	return a.environment
}

func (a *AppConfig) GetDebug() bool {
	return a.debug
}

func (a *AppConfig) GetLogLevel() string {
	return a.logLevel
}

func (a *AppConfig) GetFeatures() map[string]bool {
	// Return a copy to prevent external modification
	featuresCopy := make(map[string]bool)
	for k, v := range a.features {
		featuresCopy[k] = v
	}
	return featuresCopy
}

func (a *AppConfig) GetDatabaseConfig() *DatabaseConfig {
	return a.databaseConfig
}

func (a *AppConfig) GetAPIConfig() *APIClientConfig {
	return a.apiConfig
}

// Setters
func (a *AppConfig) SetEnvironment(env string) {
	a.environment = env
}

func (a *AppConfig) SetDebug(debug bool) {
	a.debug = debug
}

func (a *AppConfig) SetLogLevel(level string) {
	a.logLevel = level
}

func (a *AppConfig) SetFeature(name string, enabled bool) {
	if a.features == nil {
		a.features = make(map[string]bool)
	}
	a.features[name] = enabled
}

func (a *AppConfig) SetDatabaseConfig(config *DatabaseConfig) {
	a.databaseConfig = config
}

func (a *AppConfig) SetAPIConfig(config *APIClientConfig) {
	a.apiConfig = config
}

// Clone method - creates a deep copy including nested configurations
func (a *AppConfig) Clone() Prototype {
	// Deep copy features map
	featuresCopy := make(map[string]bool)
	for k, v := range a.features {
		featuresCopy[k] = v
	}

	// Clone nested configurations
	var dbConfigClone *DatabaseConfig
	if a.databaseConfig != nil {
		dbConfigClone = a.databaseConfig.Clone().(*DatabaseConfig)
	}

	var apiConfigClone *APIClientConfig
	if a.apiConfig != nil {
		apiConfigClone = a.apiConfig.Clone().(*APIClientConfig)
	}

	return &AppConfig{
		environment:    a.environment,
		debug:          a.debug,
		logLevel:       a.logLevel,
		features:       featuresCopy,
		databaseConfig: dbConfigClone,
		apiConfig:      apiConfigClone,
	}
}

// GetSummary returns a configuration summary
func (a *AppConfig) GetSummary() string {
	return fmt.Sprintf("AppConfig(env=%s, debug=%v, logLevel=%s)", a.environment, a.debug, a.logLevel)
}

