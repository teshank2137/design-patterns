package main

import "fmt"

func main() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║     BUILDER PATTERN - SQL Query Builder Example          ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")

	builder := NewSQLQueryBuilder()
	director := NewQueryDirector(builder)

	// Example 1: Using Director to build common query patterns
	fmt.Println("\n\n📋 EXAMPLE 1: Director Building Common Query Patterns")
	fmt.Println("═══════════════════════════════════════════════════════════")

	// Get user with profile
	userQuery := director.BuildUserWithProfileQuery(123)
	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(userQuery.ToSQL())
	fmt.Println("\n📝 Query Description:", userQuery.GetDescription())

	// Get paginated products
	productsQuery := director.BuildPaginatedProductsQuery("Electronics", 1, 20)
	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(productsQuery.ToSQL())

	// Get order statistics
	statsQuery := director.BuildOrderStatisticsQuery("2024-01-01", "2024-12-31")
	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(statsQuery.ToSQL())

	// Example 2: Manual Builder Usage (Fluent Interface)
	fmt.Println("\n\n📋 EXAMPLE 2: Manual Builder Usage (Fluent Interface)")
	fmt.Println("═══════════════════════════════════════════════════════════")

	manualQuery := builder.
		Select([]string{"id", "name", "email"}).
		From("users").
		Where("age", ">=", 18).
		AndWhere("active", "=", true).
		OrderBy("created_at", "DESC").
		Limit(10).
		Build()

	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(manualQuery.ToSQL())

	// Example 3: Complex Query with Joins
	fmt.Println("\n\n📋 EXAMPLE 3: Complex Query with Multiple Joins")
	fmt.Println("═══════════════════════════════════════════════════════════")

	complexQuery := builder.
		Select([]string{"orders.id", "orders.total", "users.email", "products.name as product_name"}).
		From("orders").
		InnerJoin("users", "orders.user_id = users.id").
		InnerJoin("order_items", "orders.id = order_items.order_id").
		InnerJoin("products", "order_items.product_id = products.id").
		Where("orders.status", "=", "completed").
		AndWhere("orders.created_at", ">=", "2024-01-01").
		GroupBy([]string{"orders.id", "orders.total", "users.email", "products.name"}).
		OrderBy("orders.total", "DESC").
		Limit(50).
		Build()

	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(complexQuery.ToSQL())

	// Example 4: Director Building Analytics Query
	fmt.Println("\n\n📋 EXAMPLE 4: Director Building Analytics Query")
	fmt.Println("═══════════════════════════════════════════════════════════")

	duplicateQuery := director.BuildDuplicateEmailQuery()
	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(duplicateQuery.ToSQL())

	// Example 5: Director Building Feed Query
	fmt.Println("\n\n📋 EXAMPLE 5: Director Building Social Feed Query")
	fmt.Println("═══════════════════════════════════════════════════════════")

	feedQuery := director.BuildRecentPostsQuery(15)
	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(feedQuery.ToSQL())

	// Example 6: Custom Query via Director
	fmt.Println("\n\n📋 EXAMPLE 6: Custom Query via Director")
	fmt.Println("═══════════════════════════════════════════════════════════")

	limit := 10
	customQuery := director.BuildCustomQuery(QueryConfig{
		Select: []string{"users.id", "users.email", "COUNT(orders.id) as order_count"},
		From:   "users",
		Joins: []JoinConfig{
			{Type: "LEFT", Table: "orders", Condition: "users.id = orders.user_id"},
		},
		Where: []WhereCondition{
			{Field: "users.created_at", Operator: ">=", Value: "2024-01-01"},
		},
		GroupBy: []string{"users.id", "users.email"},
		Having:  "COUNT(orders.id) > 5",
		OrderBy: []OrderByConfig{
			{Field: "order_count", Direction: "DESC"},
		},
		Limit: &limit,
	})

	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(customQuery.ToSQL())

	// Example 7: Demonstrating Builder Reset
	fmt.Println("\n\n📋 EXAMPLE 7: Builder Reset and Reuse")
	fmt.Println("═══════════════════════════════════════════════════════════")

	query1 := builder.
		Select([]string{"id", "name"}).
		From("products").
		Build()

	fmt.Println("\n✅ First Query:")
	fmt.Println(query1.ToSQL())

	// Builder is automatically reset after build()
	query2 := builder.
		Select([]string{"id", "email"}).
		From("users").
		Build()

	fmt.Println("\n✅ Second Query (after reset):")
	fmt.Println(query2.ToSQL())

	// Example 8: User Activity Summary
	fmt.Println("\n\n📋 EXAMPLE 8: Director Building User Activity Summary")
	fmt.Println("═══════════════════════════════════════════════════════════")

	activityQuery := director.BuildUserActivitySummaryQuery(456)
	fmt.Println("\n✅ Generated SQL:")
	fmt.Println(activityQuery.ToSQL())
}

// QueryService demonstrates real-world usage
type QueryService struct {
	director *QueryDirector
	builder  *SQLQueryBuilder
}

// NewQueryService creates a new query service
func NewQueryService() *QueryService {
	builder := NewSQLQueryBuilder()
	director := NewQueryDirector(builder)
	return &QueryService{
		director: director,
		builder:  builder,
	}
}

// GetUserWithProfile gets user by ID with profile
func (s *QueryService) GetUserWithProfile(userId int) *Query {
	return s.director.BuildUserWithProfileQuery(userId)
}

// GetProductsByCategory gets products by category with pagination
func (s *QueryService) GetProductsByCategory(category string, page, pageSize int) *Query {
	return s.director.BuildPaginatedProductsQuery(category, page, pageSize)
}

// GetOrderStatistics gets order statistics for a date range
func (s *QueryService) GetOrderStatistics(startDate, endDate string) *Query {
	return s.director.BuildOrderStatisticsQuery(startDate, endDate)
}

