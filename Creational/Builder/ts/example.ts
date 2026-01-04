import { SQLQueryBuilder } from './QueryBuilder';
import { QueryDirector } from './Director';
import { Query } from './Query';

/**
 * Example demonstrating the Builder Pattern with Director
 * 
 * This example shows a real-world use case: SQL Query Builder
 * Used in ORMs like Sequelize, TypeORM, Prisma, and database libraries
 */

function builderPatternExample() {
  console.log('╔════════════════════════════════════════════════════════════╗');
  console.log('║     BUILDER PATTERN - SQL Query Builder Example          ║');
  console.log('╚════════════════════════════════════════════════════════════╝');

  const builder = new SQLQueryBuilder();
  const director = new QueryDirector(builder);

  // Example 1: Using Director to build common query patterns
  console.log('\n\n📋 EXAMPLE 1: Director Building Common Query Patterns');
  console.log('═══════════════════════════════════════════════════════════');

  // Get user with profile
  const userQuery = director.buildUserWithProfileQuery(123);
  console.log('\n✅ Generated SQL:');
  console.log(userQuery.toSQL());
  console.log('\n📝 Query Description:', userQuery.getDescription());

  // Get paginated products
  const productsQuery = director.buildPaginatedProductsQuery('Electronics', 1, 20);
  console.log('\n✅ Generated SQL:');
  console.log(productsQuery.toSQL());

  // Get order statistics
  const statsQuery = director.buildOrderStatisticsQuery('2024-01-01', '2024-12-31');
  console.log('\n✅ Generated SQL:');
  console.log(statsQuery.toSQL());

  // Example 2: Manual Builder Usage (Fluent Interface)
  console.log('\n\n📋 EXAMPLE 2: Manual Builder Usage (Fluent Interface)');
  console.log('═══════════════════════════════════════════════════════════');

  const manualQuery = builder
    .select(['id', 'name', 'email'])
    .from('users')
    .where('age', '>=', 18)
    .andWhere('active', '=', true)
    .orderBy('created_at', 'DESC')
    .limit(10)
    .build();

  console.log('\n✅ Generated SQL:');
  console.log(manualQuery.toSQL());

  // Example 3: Complex Query with Joins
  console.log('\n\n📋 EXAMPLE 3: Complex Query with Multiple Joins');
  console.log('═══════════════════════════════════════════════════════════');

  const complexQuery = builder
    .select(['orders.id', 'orders.total', 'users.email', 'products.name as product_name'])
    .from('orders')
    .innerJoin('users', 'orders.user_id = users.id')
    .innerJoin('order_items', 'orders.id = order_items.order_id')
    .innerJoin('products', 'order_items.product_id = products.id')
    .where('orders.status', '=', 'completed')
    .andWhere('orders.created_at', '>=', '2024-01-01')
    .groupBy(['orders.id', 'orders.total', 'users.email', 'products.name'])
    .orderBy('orders.total', 'DESC')
    .limit(50)
    .build();

  console.log('\n✅ Generated SQL:');
  console.log(complexQuery.toSQL());

  // Example 4: Director Building Analytics Query
  console.log('\n\n📋 EXAMPLE 4: Director Building Analytics Query');
  console.log('═══════════════════════════════════════════════════════════');

  const duplicateQuery = director.buildDuplicateEmailQuery();
  console.log('\n✅ Generated SQL:');
  console.log(duplicateQuery.toSQL());

  // Example 5: Director Building Feed Query
  console.log('\n\n📋 EXAMPLE 5: Director Building Social Feed Query');
  console.log('═══════════════════════════════════════════════════════════');

  const feedQuery = director.buildRecentPostsQuery(15);
  console.log('\n✅ Generated SQL:');
  console.log(feedQuery.toSQL());

  // Example 6: Custom Query via Director
  console.log('\n\n📋 EXAMPLE 6: Custom Query via Director');
  console.log('═══════════════════════════════════════════════════════════');

  const customQuery = director.buildCustomQuery({
    select: ['users.id', 'users.email', 'COUNT(orders.id) as order_count'],
    from: 'users',
    joins: [
      { type: 'LEFT', table: 'orders', condition: 'users.id = orders.user_id' }
    ],
    where: [
      { field: 'users.created_at', operator: '>=', value: '2024-01-01' }
    ],
    groupBy: ['users.id', 'users.email'],
    having: 'COUNT(orders.id) > 5',
    orderBy: [{ field: 'order_count', direction: 'DESC' }],
    limit: 10
  });

  console.log('\n✅ Generated SQL:');
  console.log(customQuery.toSQL());

  // Example 7: Demonstrating Builder Reset
  console.log('\n\n📋 EXAMPLE 7: Builder Reset and Reuse');
  console.log('═══════════════════════════════════════════════════════════');

  const query1 = builder
    .select(['id', 'name'])
    .from('products')
    .build();

  console.log('\n✅ First Query:');
  console.log(query1.toSQL());

  // Builder is automatically reset after build()
  const query2 = builder
    .select(['id', 'email'])
    .from('users')
    .build();

  console.log('\n✅ Second Query (after reset):');
  console.log(query2.toSQL());
}

/**
 * Real-world usage example: Query Service
 * This shows how the Builder pattern is used in actual applications
 */
export class QueryService {
  private director: QueryDirector;
  private builder: SQLQueryBuilder;

  constructor() {
    this.builder = new SQLQueryBuilder();
    this.director = new QueryDirector(this.builder);
  }

  /**
   * Get user by ID with profile
   */
  getUserWithProfile(userId: number): Query {
    return this.director.buildUserWithProfileQuery(userId);
  }

  /**
   * Get products by category with pagination
   */
  getProductsByCategory(category: string, page: number, pageSize: number = 20): Query {
    return this.director.buildPaginatedProductsQuery(category, page, pageSize);
  }

  /**
   * Get order statistics for a date range
   */
  getOrderStatistics(startDate: string, endDate: string): Query {
    return this.director.buildOrderStatisticsQuery(startDate, endDate);
  }

  /**
   * Build a custom query
   */
  buildCustom(config: any): Query {
    return this.director.buildCustomQuery(config);
  }
}

// Run the example if this file is executed directly
declare const require: any;
declare const module: any;
if (typeof require !== 'undefined' && require.main === module) {
  builderPatternExample();
}

