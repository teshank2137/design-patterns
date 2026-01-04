import { QueryBuilder } from './QueryBuilder';
import { Query } from './Query';

/**
 * Director
 * Defines common query patterns used in real-world applications
 * The Director knows the construction steps but delegates to the Builder
 */
export class QueryDirector {
  private builder: QueryBuilder;

  constructor(builder: QueryBuilder) {
    this.builder = builder;
  }

  /**
   * Change the builder being used
   */
  setBuilder(builder: QueryBuilder): void {
    this.builder = builder;
  }

  /**
   * Build a query to get user with their profile
   * Common pattern: User authentication and profile retrieval
   */
  buildUserWithProfileQuery(userId: number): Query {
    console.log('\n👤 Director: Building User with Profile Query...');
    this.builder.reset();
    
    return this.builder
      .select(['users.id', 'users.email', 'users.username', 'profiles.first_name', 'profiles.last_name', 'profiles.bio'])
      .from('users')
      .leftJoin('profiles', 'users.id = profiles.user_id')
      .where('users.id', '=', userId)
      .where('users.active', '=', true)
      .build();
  }

  /**
   * Build a query to get paginated product list
   * Common pattern: E-commerce product listings with pagination
   */
  buildPaginatedProductsQuery(category: string, page: number, pageSize: number = 20): Query {
    console.log('\n🛍️  Director: Building Paginated Products Query...');
    this.builder.reset();
    
    const offset = (page - 1) * pageSize;
    
    return this.builder
      .select(['products.id', 'products.name', 'products.price', 'products.stock', 'categories.name as category_name'])
      .from('products')
      .innerJoin('categories', 'products.category_id = categories.id')
      .where('categories.name', '=', category)
      .where('products.active', '=', true)
      .where('products.stock', '>', 0)
      .orderBy('products.price', 'ASC')
      .limit(pageSize)
      .offset(offset)
      .build();
  }

  /**
   * Build a query to get order statistics
   * Common pattern: Analytics and reporting queries
   */
  buildOrderStatisticsQuery(startDate: string, endDate: string): Query {
    console.log('\n📊 Director: Building Order Statistics Query...');
    this.builder.reset();
    
    return this.builder
      .select(['DATE(orders.created_at) as order_date', 'COUNT(*) as total_orders', 'SUM(orders.total) as total_revenue'])
      .from('orders')
      .where('orders.created_at', '>=', startDate)
      .where('orders.created_at', '<=', endDate)
      .where('orders.status', '=', 'completed')
      .groupBy(['DATE(orders.created_at)'])
      .orderBy('order_date', 'ASC')
      .build();
  }

  /**
   * Build a query to find duplicate emails
   * Common pattern: Data validation and cleanup queries
   */
  buildDuplicateEmailQuery(): Query {
    console.log('\n🔍 Director: Building Duplicate Email Query...');
    this.builder.reset();
    
    return this.builder
      .selectDistinct(['email', 'COUNT(*) as count'])
      .from('users')
      .groupBy(['email'])
      .having('COUNT(*) > 1')
      .orderBy('count', 'DESC')
      .build();
  }

  /**
   * Build a query to get recent posts with author info
   * Common pattern: Blog/social media feed queries
   */
  buildRecentPostsQuery(limit: number = 10): Query {
    console.log('\n📝 Director: Building Recent Posts Query...');
    this.builder.reset();
    
    return this.builder
      .select(['posts.id', 'posts.title', 'posts.content', 'posts.created_at', 'users.username as author'])
      .from('posts')
      .innerJoin('users', 'posts.author_id = users.id')
      .where('posts.published', '=', true)
      .orderBy('posts.created_at', 'DESC')
      .limit(limit)
      .build();
  }

  /**
   * Build a query to get user activity summary
   * Common pattern: Dashboard and activity tracking
   */
  buildUserActivitySummaryQuery(userId: number): Query {
    console.log('\n📈 Director: Building User Activity Summary Query...');
    this.builder.reset();
    
    return this.builder
      .select([
        'users.id',
        'users.username',
        'COUNT(DISTINCT posts.id) as post_count',
        'COUNT(DISTINCT comments.id) as comment_count',
        'MAX(posts.created_at) as last_post_date'
      ])
      .from('users')
      .leftJoin('posts', 'users.id = posts.author_id')
      .leftJoin('comments', 'users.id = comments.user_id')
      .where('users.id', '=', userId)
      .groupBy(['users.id', 'users.username'])
      .build();
  }

  /**
   * Build a custom query
   * Allows for manual specification of query components
   */
  buildCustomQuery(config: {
    select?: string[];
    from?: string;
    joins?: Array<{ type: 'INNER' | 'LEFT' | 'RIGHT'; table: string; condition: string }>;
    where?: Array<{ field: string; operator: string; value: any }>;
    groupBy?: string[];
    having?: string;
    orderBy?: Array<{ field: string; direction: 'ASC' | 'DESC' }>;
    limit?: number;
    offset?: number;
    distinct?: boolean;
  }): Query {
    console.log('\n🔧 Director: Building Custom Query...');
    this.builder.reset();
    
    if (config.select) {
      if (config.distinct) {
        this.builder.selectDistinct(config.select);
      } else {
        this.builder.select(config.select);
      }
    }
    
    if (config.from) {
      this.builder.from(config.from);
    }
    
    if (config.joins) {
      for (const join of config.joins) {
        if (join.type === 'INNER') {
          this.builder.innerJoin(join.table, join.condition);
        } else if (join.type === 'LEFT') {
          this.builder.leftJoin(join.table, join.condition);
        } else if (join.type === 'RIGHT') {
          this.builder.rightJoin(join.table, join.condition);
        }
      }
    }
    
    if (config.where) {
      for (let i = 0; i < config.where.length; i++) {
        const condition = config.where[i];
        if (i === 0) {
          this.builder.where(condition.field, condition.operator, condition.value);
        } else {
          this.builder.andWhere(condition.field, condition.operator, condition.value);
        }
      }
    }
    
    if (config.groupBy) {
      this.builder.groupBy(config.groupBy);
    }
    
    if (config.having) {
      this.builder.having(config.having);
    }
    
    if (config.orderBy) {
      for (const order of config.orderBy) {
        this.builder.orderBy(order.field, order.direction);
      }
    }
    
    if (config.limit !== undefined) {
      this.builder.limit(config.limit);
    }
    
    if (config.offset !== undefined) {
      this.builder.offset(config.offset);
    }
    
    return this.builder.build();
  }
}
