package main

import (
	"fmt"
	"sync"
)

/**
 * Database Connection Manager (Singleton)
 *
 * Real-world use case: Managing database connections in applications
 * Ensures only one connection pool/manager exists throughout the application
 * Used in frameworks like GORM, Ent, database/sql wrappers
 */
type DatabaseConnectionManager struct {
	connections      map[string]interface{}
	isConnected      bool
	connectionString string
	mu               sync.RWMutex // For thread safety
}

var (
	dbManagerInstance *DatabaseConnectionManager
	dbManagerOnce     sync.Once // Ensures thread-safe initialization
)

// GetInstance returns the singleton instance
// Uses sync.Once for thread-safe lazy initialization
func GetDatabaseManagerInstance() *DatabaseConnectionManager {
	dbManagerOnce.Do(func() {
		dbManagerInstance = &DatabaseConnectionManager{
			connections: make(map[string]interface{}),
			isConnected: false,
		}
		fmt.Println("[DatabaseManager] Instance created")
	})
	return dbManagerInstance
}

// Connect connects to the database
func (d *DatabaseConnectionManager) Connect(connectionString string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.isConnected {
		fmt.Println("[DatabaseManager] Already connected")
		return
	}

	d.connectionString = connectionString
	d.isConnected = true
	fmt.Printf("[DatabaseManager] Connected to: %s\n", connectionString)
}

// Disconnect disconnects from the database
func (d *DatabaseConnectionManager) Disconnect() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if !d.isConnected {
		fmt.Println("[DatabaseManager] Not connected")
		return
	}

	d.connections = make(map[string]interface{})
	d.isConnected = false
	d.connectionString = ""
	fmt.Println("[DatabaseManager] Disconnected")
}

// GetConnection gets a connection by name
func (d *DatabaseConnectionManager) GetConnection(name string) interface{} {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.connections[name]
}

// AddConnection adds a connection
func (d *DatabaseConnectionManager) AddConnection(name string, connection interface{}) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.connections[name] = connection
	fmt.Printf("[DatabaseManager] Added connection: %s\n", name)
}

// IsConnected checks if connected
func (d *DatabaseConnectionManager) IsConnected() bool {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.isConnected
}

// GetConnectionString returns the connection string
func (d *DatabaseConnectionManager) GetConnectionString() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.connectionString
}

// GetConnectionCount returns the number of connections
func (d *DatabaseConnectionManager) GetConnectionCount() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.connections)
}
