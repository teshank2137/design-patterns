package main

import "fmt"

/**
 * Product: SQL Query
 * The complex object that will be built by the Builder
 */

// WhereCondition represents a WHERE clause condition
type WhereCondition struct {
	Field    string
	Operator string
	Value    interface{}
}

// Join represents a JOIN clause
type Join struct {
	Type      string
	Table     string
	Condition string
}

// OrderBy represents an ORDER BY clause
type OrderBy struct {
	Field     string
	Direction string // "ASC" or "DESC"
}

// Query represents a SQL query
type Query struct {
	selectFields []string
	fromTable    string
	whereConditions []WhereCondition
	joins        []Join
	orderBy      []OrderBy
	groupBy      []string
	having       string
	limitValue   *int
	offsetValue  *int
	distinct     bool
}

// NewQuery creates a new empty query
func NewQuery() *Query {
	return &Query{
		selectFields:    make([]string, 0),
		whereConditions: make([]WhereCondition, 0),
		joins:           make([]Join, 0),
		orderBy:         make([]OrderBy, 0),
		groupBy:         make([]string, 0),
	}
}

// Getters
func (q *Query) GetSelectFields() []string {
	return q.selectFields
}

func (q *Query) GetFromTable() string {
	return q.fromTable
}

func (q *Query) GetWhereConditions() []WhereCondition {
	return q.whereConditions
}

func (q *Query) GetJoins() []Join {
	return q.joins
}

func (q *Query) GetOrderBy() []OrderBy {
	return q.orderBy
}

func (q *Query) GetGroupBy() []string {
	return q.groupBy
}

func (q *Query) GetHaving() string {
	return q.having
}

func (q *Query) GetLimit() *int {
	return q.limitValue
}

func (q *Query) GetOffset() *int {
	return q.offsetValue
}

func (q *Query) IsDistinct() bool {
	return q.distinct
}

// Setters (used by Builder)
func (q *Query) SetSelectFields(fields []string) {
	q.selectFields = fields
}

func (q *Query) SetFromTable(table string) {
	q.fromTable = table
}

func (q *Query) AddWhereCondition(field, operator string, value interface{}) {
	q.whereConditions = append(q.whereConditions, WhereCondition{
		Field:    field,
		Operator: operator,
		Value:    value,
	})
}

func (q *Query) AddJoin(joinType, table, condition string) {
	q.joins = append(q.joins, Join{
		Type:      joinType,
		Table:     table,
		Condition: condition,
	})
}

func (q *Query) AddOrderBy(field, direction string) {
	q.orderBy = append(q.orderBy, OrderBy{
		Field:     field,
		Direction: direction,
	})
}

func (q *Query) SetGroupBy(fields []string) {
	q.groupBy = fields
}

func (q *Query) SetHaving(condition string) {
	q.having = condition
}

func (q *Query) SetLimit(limit int) {
	q.limitValue = &limit
}

func (q *Query) SetOffset(offset int) {
	q.offsetValue = &offset
}

func (q *Query) SetDistinct(distinct bool) {
	q.distinct = distinct
}

// ToSQL builds the final SQL query string
func (q *Query) ToSQL() string {
	sql := ""

	// SELECT clause
	if q.distinct {
		sql += "SELECT DISTINCT "
	} else {
		sql += "SELECT "
	}

	if len(q.selectFields) == 0 {
		sql += "*"
	} else {
		sql += joinStrings(q.selectFields, ", ")
	}

	// FROM clause
	if q.fromTable != "" {
		sql += " FROM " + q.fromTable
	}

	// JOIN clauses
	for _, join := range q.joins {
		sql += " " + join.Type + " JOIN " + join.Table + " ON " + join.Condition
	}

	// WHERE clause
	if len(q.whereConditions) > 0 {
		sql += " WHERE "
		conditions := make([]string, 0, len(q.whereConditions))
		for _, cond := range q.whereConditions {
			value := formatValue(cond.Value)
			conditions = append(conditions, cond.Field+" "+cond.Operator+" "+value)
		}
		sql += joinStrings(conditions, " AND ")
	}

	// GROUP BY clause
	if len(q.groupBy) > 0 {
		sql += " GROUP BY " + joinStrings(q.groupBy, ", ")
	}

	// HAVING clause
	if q.having != "" {
		sql += " HAVING " + q.having
	}

	// ORDER BY clause
	if len(q.orderBy) > 0 {
		sql += " ORDER BY "
		orders := make([]string, 0, len(q.orderBy))
		for _, order := range q.orderBy {
			orders = append(orders, order.Field+" "+order.Direction)
		}
		sql += joinStrings(orders, ", ")
	}

	// LIMIT clause
	if q.limitValue != nil {
		sql += " LIMIT " + intToString(*q.limitValue)
	}

	// OFFSET clause
	if q.offsetValue != nil {
		sql += " OFFSET " + intToString(*q.offsetValue)
	}

	return sql + ";"
}

// GetDescription returns a readable description of the query
func (q *Query) GetDescription() string {
	parts := make([]string, 0)

	if q.distinct {
		parts = append(parts, "DISTINCT")
	}
	if len(q.selectFields) > 0 {
		parts = append(parts, "SELECT: "+joinStrings(q.selectFields, ", "))
	}
	if q.fromTable != "" {
		parts = append(parts, "FROM: "+q.fromTable)
	}
	if len(q.joins) > 0 {
		parts = append(parts, "JOINS: "+intToString(len(q.joins)))
	}
	if len(q.whereConditions) > 0 {
		parts = append(parts, "WHERE: "+intToString(len(q.whereConditions))+" conditions")
	}
	if len(q.groupBy) > 0 {
		parts = append(parts, "GROUP BY: "+joinStrings(q.groupBy, ", "))
	}
	if len(q.orderBy) > 0 {
		parts = append(parts, "ORDER BY: "+intToString(len(q.orderBy))+" fields")
	}
	if q.limitValue != nil {
		parts = append(parts, "LIMIT: "+intToString(*q.limitValue))
	}
	if q.offsetValue != nil {
		parts = append(parts, "OFFSET: "+intToString(*q.offsetValue))
	}

	return joinStrings(parts, " | ")
}

// Helper functions
func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

func formatValue(value interface{}) string {
	switch v := value.(type) {
	case string:
		return "'" + v + "'"
	case int, int32, int64:
		return intToString(v.(int))
	case float32, float64:
		return floatToString(v.(float64))
	default:
		return "'" + fmt.Sprintf("%v", v) + "'"
	}
}

func intToString(i int) string {
	return fmt.Sprintf("%d", i)
}

func floatToString(f float64) string {
	return fmt.Sprintf("%.2f", f)
}

