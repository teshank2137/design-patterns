# Builder Design Pattern - SQL Query Builder Example

This example demonstrates the **Builder Design Pattern** with a **Director** using a real-world SQL Query Builder, similar to those used in ORMs like Sequelize, TypeORM, Prisma, and database libraries.

## Overview

The Builder Pattern constructs complex objects step by step. It allows you to produce different types and representations of an object using the same construction code. The Director defines the order of construction steps for common patterns.

## Real-World Use Case

SQL Query Builders are widely used in software engineering:
- **ORMs**: Sequelize, TypeORM, Prisma, SQLAlchemy
- **Database Libraries**: Knex.js, Drizzle ORM
- **API Frameworks**: Laravel Query Builder, Django ORM
- **Data Access Layers**: Repository pattern implementations

## Structure

```
ts/
├── Query.ts              # Product: SQL Query object
├── QueryBuilder.ts       # Builder: Interface and implementation
├── Director.ts           # Director: Common query patterns
├── example.ts            # Usage examples
└── README.md             # This file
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
- `select()`, `from()`, `where()`, `join()`, etc.
- `build()` - Returns the final Query object
- `reset()` - Resets the builder for reuse

### 3. Concrete Builder (SQLQueryBuilder)
Implements the building steps and provides a fluent interface.

### 4. Director (QueryDirector)
Knows how to build common query patterns:
- `buildUserWithProfileQuery()` - User authentication queries
- `buildPaginatedProductsQuery()` - E-commerce listings
- `buildOrderStatisticsQuery()` - Analytics queries
- `buildDuplicateEmailQuery()` - Data validation queries
- `buildRecentPostsQuery()` - Social feed queries

## Benefits

1. **Step-by-Step Construction**: Build complex queries incrementally
2. **Fluent Interface**: Chainable methods for readable code
3. **Reusability**: Same builder can create different queries
4. **Separation of Concerns**: Director handles common patterns
5. **Flexibility**: Can build queries manually or use Director

## Usage

### Using Director (Recommended for Common Patterns)

```typescript
const builder = new SQLQueryBuilder();
const director = new QueryDirector(builder);

// Build a common query pattern
const query = director.buildUserWithProfileQuery(123);
console.log(query.toSQL());
```

### Manual Builder Usage (Fluent Interface)

```typescript
const builder = new SQLQueryBuilder();

const query = builder
  .select(['id', 'name', 'email'])
  .from('users')
  .where('age', '>=', 18)
  .andWhere('active', '=', true)
  .orderBy('created_at', 'DESC')
  .limit(10)
  .build();

console.log(query.toSQL());
```

### Complex Query with Joins

```typescript
const query = builder
  .select(['orders.id', 'orders.total', 'users.email'])
  .from('orders')
  .innerJoin('users', 'orders.user_id = users.id')
  .where('orders.status', '=', 'completed')
  .groupBy(['orders.id', 'orders.total', 'users.email'])
  .orderBy('orders.total', 'DESC')
  .limit(50)
  .build();
```

## Running the Example

```bash
# Compile TypeScript
tsc

# Run the example
node example.js
```

Or using ts-node:

```bash
ts-node example.ts
```

## Real-World Applications

### ORMs (Object-Relational Mappers)
```typescript
// Similar to TypeORM
const users = await queryBuilder
  .select('user')
  .from(User, 'user')
  .where('user.age > :age', { age: 18 })
  .getMany();
```

### Database Libraries
```typescript
// Similar to Knex.js
const users = await knex('users')
  .select('id', 'name')
  .where('active', true)
  .orderBy('created_at', 'desc')
  .limit(10);
```

### API Query Builders
```typescript
// Similar to Laravel Query Builder
DB::table('users')
  ->select('id', 'name', 'email')
  ->where('active', true)
  ->orderBy('created_at', 'desc')
  ->get();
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

## Comparison with Other Patterns

### vs Factory Pattern
- **Factory**: Creates objects of a single type
- **Builder**: Constructs complex objects step by step

### vs Abstract Factory
- **Abstract Factory**: Creates families of related objects
- **Builder**: Constructs one complex object incrementally

## Extending the Example

To add new query patterns:

1. Add a new method to `QueryDirector`:
   ```typescript
   buildCustomPatternQuery(): Query {
     return this.builder
       .select([...])
       .from('...')
       .where('...', '=', '...')
       .build();
   }
   ```

2. Or use the builder directly for one-off queries

That's it! No need to modify existing code.

