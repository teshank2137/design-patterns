# Builder Design Pattern - SQL Query Builder Example (Go)

This example demonstrates the **Builder Design Pattern** with a **Director** using a real-world SQL Query Builder, similar to those used in ORMs and database libraries.

## Overview

The Builder Pattern constructs complex objects step by step. It allows you to produce different types and representations of an object using the same construction code. The Director defines the order of construction steps for common patterns.

## Real-World Use Case

SQL Query Builders are widely used in software engineering:
- **ORMs**: GORM, Ent, SQLBoiler
- **Database Libraries**: sqlx, database/sql wrappers
- **API Frameworks**: Beego, Gin with query builders
- **Data Access Layers**: Repository pattern implementations

## Structure

```
go/
├── query.go           # Product: SQL Query object
├── query_builder.go   # Builder: Interface and implementation
├── director.go        # Director: Common query patterns
├── main.go            # Usage examples
├── go.mod             # Go module file
└── README.md          # This file
```

## Key Components

### 1. Product (Query)
The complex object being built. Contains all SQL query components:
- SELECT fields
- FROM table
- WHERE conditions
- JOINs
- ORDER BY
- GROUP BY
- HAVING
- LIMIT/OFFSET

### 2. Builder Interface (QueryBuilder)
Defines the construction steps:
- `Select()`, `From()`, `Where()`, `Join()`, etc.
- `Build()` - Returns the final Query object
- `Reset()` - Resets the builder for reuse

### 3. Concrete Builder (SQLQueryBuilder)
Implements the building steps and provides a fluent interface.

### 4. Director (QueryDirector)
Knows how to build common query patterns:
- `BuildUserWithProfileQuery()` - User authentication queries
- `BuildPaginatedProductsQuery()` - E-commerce listings
- `BuildOrderStatisticsQuery()` - Analytics queries
- `BuildDuplicateEmailQuery()` - Data validation queries
- `BuildRecentPostsQuery()` - Social feed queries

## Benefits

1. **Step-by-Step Construction**: Build complex queries incrementally
2. **Fluent Interface**: Chainable methods for readable code
3. **Reusability**: Same builder can create different queries
4. **Separation of Concerns**: Director handles common patterns
5. **Flexibility**: Can build queries manually or use Director

## Usage

### Using Director (Recommended for Common Patterns)

```go
builder := NewSQLQueryBuilder()
director := NewQueryDirector(builder)

// Build a common query pattern
query := director.BuildUserWithProfileQuery(123)
fmt.Println(query.ToSQL())
```

### Manual Builder Usage (Fluent Interface)

```go
builder := NewSQLQueryBuilder()

query := builder.
    Select([]string{"id", "name", "email"}).
    From("users").
    Where("age", ">=", 18).
    AndWhere("active", "=", true).
    OrderBy("created_at", "DESC").
    Limit(10).
    Build()

fmt.Println(query.ToSQL())
```

### Complex Query with Joins

```go
query := builder.
    Select([]string{"orders.id", "orders.total", "users.email"}).
    From("orders").
    InnerJoin("users", "orders.user_id = users.id").
    Where("orders.status", "=", "completed").
    GroupBy([]string{"orders.id", "orders.total", "users.email"}).
    OrderBy("orders.total", "DESC").
    Limit(50).
    Build()
```

## Running the Example

```bash
# Navigate to the go directory
cd go

# Run the example
go run .

# Or build and run
go build -o builder-example
./builder-example
```

## Real-World Applications

### ORMs (Object-Relational Mappers)
```go
// Similar to GORM
db.Where("age > ?", 18).
   Where("active = ?", true).
   Order("created_at desc").
   Limit(10).
   Find(&users)
```

### Database Libraries
```go
// Similar to sqlx
query := `SELECT id, name FROM users WHERE age >= $1 AND active = $2 ORDER BY created_at DESC LIMIT $3`
rows, err := db.Query(query, 18, true, 10)
```

## Design Pattern Benefits

- ✅ **Complex Object Construction**: Handles complex queries step by step
- ✅ **Fluent Interface**: Readable, chainable API
- ✅ **Reusability**: Same builder for different queries
- ✅ **Director Pattern**: Encapsulates common construction patterns
- ✅ **Flexibility**: Can build manually or use predefined patterns

## When to Use Builder Pattern

- ✅ Object has many optional parameters
- ✅ Construction process is complex
- ✅ Need different representations of the same object
- ✅ Want to avoid constructor with many parameters
- ✅ Need step-by-step construction with validation

## Go-Specific Features

- **Interfaces**: Go's implicit interface satisfaction
- **Method Chaining**: Returns `QueryBuilder` for fluent interface
- **Pointer Receivers**: Efficient for builder pattern
- **Error Handling**: Can be extended with error returns

## Extending the Example

To add new query patterns:

1. Add a new method to `QueryDirector`:
   ```go
   func (d *QueryDirector) BuildCustomPatternQuery() *Query {
       return d.builder.
           Select([]string{...}).
           From("...").
           Where("...", "=", "...").
           Build()
   }
   ```

2. Or use the builder directly for one-off queries

That's it! No need to modify existing code.

