package main

import "fmt"

/**
 * Director
 * Defines common query patterns used in real-world applications
 * The Director knows the construction steps but delegates to the Builder
 */
type QueryDirector struct {
	builder QueryBuilder
}

// NewQueryDirector creates a new query director
func NewQueryDirector(builder QueryBuilder) *QueryDirector {
	return &QueryDirector{builder: builder}
}

// SetBuilder changes the builder being used
func (d *QueryDirector) SetBuilder(builder QueryBuilder) {
	d.builder = builder
}

// BuildUserWithProfileQuery builds a query to get user with their profile
// Common pattern: User authentication and profile retrieval
func (d *QueryDirector) BuildUserWithProfileQuery(userId int) *Query {
	fmt.Println("\n👤 Director: Building User with Profile Query...")
	d.builder.Reset()

	return d.builder.
		Select([]string{"users.id", "users.email", "users.username", "profiles.first_name", "profiles.last_name", "profiles.bio"}).
		From("users").
		LeftJoin("profiles", "users.id = profiles.user_id").
		Where("users.id", "=", userId).
		AndWhere("users.active", "=", true).
		Build()
}

// BuildPaginatedProductsQuery builds a query to get paginated product list
// Common pattern: E-commerce product listings with pagination
func (d *QueryDirector) BuildPaginatedProductsQuery(category string, page, pageSize int) *Query {
	fmt.Println("\n🛍️  Director: Building Paginated Products Query...")
	d.builder.Reset()

	offset := (page - 1) * pageSize

	return d.builder.
		Select([]string{"products.id", "products.name", "products.price", "products.stock", "categories.name as category_name"}).
		From("products").
		InnerJoin("categories", "products.category_id = categories.id").
		Where("categories.name", "=", category).
		AndWhere("products.active", "=", true).
		AndWhere("products.stock", ">", 0).
		OrderBy("products.price", "ASC").
		Limit(pageSize).
		Offset(offset).
		Build()
}

// BuildOrderStatisticsQuery builds a query to get order statistics
// Common pattern: Analytics and reporting queries
func (d *QueryDirector) BuildOrderStatisticsQuery(startDate, endDate string) *Query {
	fmt.Println("\n📊 Director: Building Order Statistics Query...")
	d.builder.Reset()

	return d.builder.
		Select([]string{"DATE(orders.created_at) as order_date", "COUNT(*) as total_orders", "SUM(orders.total) as total_revenue"}).
		From("orders").
		Where("orders.created_at", ">=", startDate).
		AndWhere("orders.created_at", "<=", endDate).
		AndWhere("orders.status", "=", "completed").
		GroupBy([]string{"DATE(orders.created_at)"}).
		OrderBy("order_date", "ASC").
		Build()
}

// BuildDuplicateEmailQuery builds a query to find duplicate emails
// Common pattern: Data validation and cleanup queries
func (d *QueryDirector) BuildDuplicateEmailQuery() *Query {
	fmt.Println("\n🔍 Director: Building Duplicate Email Query...")
	d.builder.Reset()

	return d.builder.
		SelectDistinct([]string{"email", "COUNT(*) as count"}).
		From("users").
		GroupBy([]string{"email"}).
		Having("COUNT(*) > 1").
		OrderBy("count", "DESC").
		Build()
}

// BuildRecentPostsQuery builds a query to get recent posts with author info
// Common pattern: Blog/social media feed queries
func (d *QueryDirector) BuildRecentPostsQuery(limit int) *Query {
	fmt.Println("\n📝 Director: Building Recent Posts Query...")
	d.builder.Reset()

	return d.builder.
		Select([]string{"posts.id", "posts.title", "posts.content", "posts.created_at", "users.username as author"}).
		From("posts").
		InnerJoin("users", "posts.author_id = users.id").
		Where("posts.published", "=", true).
		OrderBy("posts.created_at", "DESC").
		Limit(limit).
		Build()
}

// BuildUserActivitySummaryQuery builds a query to get user activity summary
// Common pattern: Dashboard and activity tracking
func (d *QueryDirector) BuildUserActivitySummaryQuery(userId int) *Query {
	fmt.Println("\n📈 Director: Building User Activity Summary Query...")
	d.builder.Reset()

	return d.builder.
		Select([]string{
			"users.id",
			"users.username",
			"COUNT(DISTINCT posts.id) as post_count",
			"COUNT(DISTINCT comments.id) as comment_count",
			"MAX(posts.created_at) as last_post_date",
		}).
		From("users").
		LeftJoin("posts", "users.id = posts.author_id").
		LeftJoin("comments", "users.id = comments.user_id").
		Where("users.id", "=", userId).
		GroupBy([]string{"users.id", "users.username"}).
		Build()
}

// QueryConfig represents configuration for a custom query
type QueryConfig struct {
	Select    []string
	From      string
	Joins     []JoinConfig
	Where     []WhereCondition
	GroupBy   []string
	Having    string
	OrderBy   []OrderByConfig
	Limit     *int
	Offset    *int
	Distinct  bool
}

type JoinConfig struct {
	Type      string
	Table     string
	Condition string
}

type OrderByConfig struct {
	Field     string
	Direction string
}

// BuildCustomQuery builds a custom query based on configuration
func (d *QueryDirector) BuildCustomQuery(config QueryConfig) *Query {
	fmt.Println("\n🔧 Director: Building Custom Query...")
	d.builder.Reset()

	if config.Select != nil {
		if config.Distinct {
			d.builder.SelectDistinct(config.Select)
		} else {
			d.builder.Select(config.Select)
		}
	}

	if config.From != "" {
		d.builder.From(config.From)
	}

	for _, join := range config.Joins {
		switch join.Type {
		case "INNER":
			d.builder.InnerJoin(join.Table, join.Condition)
		case "LEFT":
			d.builder.LeftJoin(join.Table, join.Condition)
		case "RIGHT":
			d.builder.RightJoin(join.Table, join.Condition)
		}
	}

	for i, condition := range config.Where {
		if i == 0 {
			d.builder.Where(condition.Field, condition.Operator, condition.Value)
		} else {
			d.builder.AndWhere(condition.Field, condition.Operator, condition.Value)
		}
	}

	if config.GroupBy != nil {
		d.builder.GroupBy(config.GroupBy)
	}

	if config.Having != "" {
		d.builder.Having(config.Having)
	}

	for _, order := range config.OrderBy {
		d.builder.OrderBy(order.Field, order.Direction)
	}

	if config.Limit != nil {
		d.builder.Limit(*config.Limit)
	}

	if config.Offset != nil {
		d.builder.Offset(*config.Offset)
	}

	return d.builder.Build()
}

