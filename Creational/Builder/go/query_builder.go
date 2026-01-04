package main

import "fmt"

/**
 * Builder Interface
 * Defines the steps to build a SQL Query
 */
type QueryBuilder interface {
	Select(fields []string) QueryBuilder
	SelectDistinct(fields []string) QueryBuilder
	From(table string) QueryBuilder
	Where(field, operator string, value interface{}) QueryBuilder
	AndWhere(field, operator string, value interface{}) QueryBuilder
	InnerJoin(table, condition string) QueryBuilder
	LeftJoin(table, condition string) QueryBuilder
	RightJoin(table, condition string) QueryBuilder
	OrderBy(field, direction string) QueryBuilder
	GroupBy(fields []string) QueryBuilder
	Having(condition string) QueryBuilder
	Limit(count int) QueryBuilder
	Offset(count int) QueryBuilder
	Build() *Query
	Reset() QueryBuilder
}

/**
 * Concrete Builder: SQLQueryBuilder
 * Implements the building steps for SQL queries
 */
type SQLQueryBuilder struct {
	query *Query
}

// NewSQLQueryBuilder creates a new SQL query builder
func NewSQLQueryBuilder() *SQLQueryBuilder {
	builder := &SQLQueryBuilder{}
	builder.Reset()
	return builder
}

func (b *SQLQueryBuilder) Reset() QueryBuilder {
	b.query = NewQuery()
	return b
}

func (b *SQLQueryBuilder) Select(fields []string) QueryBuilder {
	fmt.Printf("[Builder] SELECT %s\n", joinStrings(fields, ", "))
	b.query.SetSelectFields(fields)
	b.query.SetDistinct(false)
	return b
}

func (b *SQLQueryBuilder) SelectDistinct(fields []string) QueryBuilder {
	fmt.Printf("[Builder] SELECT DISTINCT %s\n", joinStrings(fields, ", "))
	b.query.SetSelectFields(fields)
	b.query.SetDistinct(true)
	return b
}

func (b *SQLQueryBuilder) From(table string) QueryBuilder {
	fmt.Printf("[Builder] FROM %s\n", table)
	b.query.SetFromTable(table)
	return b
}

func (b *SQLQueryBuilder) Where(field, operator string, value interface{}) QueryBuilder {
	fmt.Printf("[Builder] WHERE %s %s %v\n", field, operator, value)
	b.query.AddWhereCondition(field, operator, value)
	return b
}

func (b *SQLQueryBuilder) AndWhere(field, operator string, value interface{}) QueryBuilder {
	fmt.Printf("[Builder] AND %s %s %v\n", field, operator, value)
	b.query.AddWhereCondition(field, operator, value)
	return b
}

func (b *SQLQueryBuilder) InnerJoin(table, condition string) QueryBuilder {
	fmt.Printf("[Builder] INNER JOIN %s ON %s\n", table, condition)
	b.query.AddJoin("INNER", table, condition)
	return b
}

func (b *SQLQueryBuilder) LeftJoin(table, condition string) QueryBuilder {
	fmt.Printf("[Builder] LEFT JOIN %s ON %s\n", table, condition)
	b.query.AddJoin("LEFT", table, condition)
	return b
}

func (b *SQLQueryBuilder) RightJoin(table, condition string) QueryBuilder {
	fmt.Printf("[Builder] RIGHT JOIN %s ON %s\n", table, condition)
	b.query.AddJoin("RIGHT", table, condition)
	return b
}

func (b *SQLQueryBuilder) OrderBy(field, direction string) QueryBuilder {
	fmt.Printf("[Builder] ORDER BY %s %s\n", field, direction)
	b.query.AddOrderBy(field, direction)
	return b
}

func (b *SQLQueryBuilder) GroupBy(fields []string) QueryBuilder {
	fmt.Printf("[Builder] GROUP BY %s\n", joinStrings(fields, ", "))
	b.query.SetGroupBy(fields)
	return b
}

func (b *SQLQueryBuilder) Having(condition string) QueryBuilder {
	fmt.Printf("[Builder] HAVING %s\n", condition)
	b.query.SetHaving(condition)
	return b
}

func (b *SQLQueryBuilder) Limit(count int) QueryBuilder {
	fmt.Printf("[Builder] LIMIT %d\n", count)
	b.query.SetLimit(count)
	return b
}

func (b *SQLQueryBuilder) Offset(count int) QueryBuilder {
	fmt.Printf("[Builder] OFFSET %d\n", count)
	b.query.SetOffset(count)
	return b
}

func (b *SQLQueryBuilder) Build() *Query {
	result := b.query
	b.Reset() // Reset for next build
	return result
}

