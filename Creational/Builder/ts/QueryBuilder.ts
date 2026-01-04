import { Query } from './Query';

/**
 * Builder Interface
 * Defines the steps to build a SQL Query
 */
export interface QueryBuilder {
  select(fields: string[]): QueryBuilder;
  selectDistinct(fields: string[]): QueryBuilder;
  from(table: string): QueryBuilder;
  where(field: string, operator: string, value: any): QueryBuilder;
  andWhere(field: string, operator: string, value: any): QueryBuilder;
  innerJoin(table: string, condition: string): QueryBuilder;
  leftJoin(table: string, condition: string): QueryBuilder;
  rightJoin(table: string, condition: string): QueryBuilder;
  orderBy(field: string, direction: 'ASC' | 'DESC'): QueryBuilder;
  groupBy(fields: string[]): QueryBuilder;
  having(condition: string): QueryBuilder;
  limit(count: number): QueryBuilder;
  offset(count: number): QueryBuilder;
  build(): Query;
  reset(): QueryBuilder;
}

/**
 * Concrete Builder: SQLQueryBuilder
 * Implements the building steps for SQL queries
 */
export class SQLQueryBuilder implements QueryBuilder {
  private query: Query;

  constructor() {
    this.reset();
  }

  reset(): QueryBuilder {
    this.query = new Query();
    return this;
  }

  select(fields: string[]): QueryBuilder {
    console.log(`[Builder] SELECT ${fields.join(', ')}`);
    this.query.setSelectFields(fields);
    this.query.setDistinct(false);
    return this;
  }

  selectDistinct(fields: string[]): QueryBuilder {
    console.log(`[Builder] SELECT DISTINCT ${fields.join(', ')}`);
    this.query.setSelectFields(fields);
    this.query.setDistinct(true);
    return this;
  }

  from(table: string): QueryBuilder {
    console.log(`[Builder] FROM ${table}`);
    this.query.setFromTable(table);
    return this;
  }

  where(field: string, operator: string, value: any): QueryBuilder {
    console.log(`[Builder] WHERE ${field} ${operator} ${value}`);
    this.query.addWhereCondition(field, operator, value);
    return this;
  }

  andWhere(field: string, operator: string, value: any): QueryBuilder {
    console.log(`[Builder] AND ${field} ${operator} ${value}`);
    this.query.addWhereCondition(field, operator, value);
    return this;
  }

  innerJoin(table: string, condition: string): QueryBuilder {
    console.log(`[Builder] INNER JOIN ${table} ON ${condition}`);
    this.query.addJoin('INNER', table, condition);
    return this;
  }

  leftJoin(table: string, condition: string): QueryBuilder {
    console.log(`[Builder] LEFT JOIN ${table} ON ${condition}`);
    this.query.addJoin('LEFT', table, condition);
    return this;
  }

  rightJoin(table: string, condition: string): QueryBuilder {
    console.log(`[Builder] RIGHT JOIN ${table} ON ${condition}`);
    this.query.addJoin('RIGHT', table, condition);
    return this;
  }

  orderBy(field: string, direction: 'ASC' | 'DESC' = 'ASC'): QueryBuilder {
    console.log(`[Builder] ORDER BY ${field} ${direction}`);
    this.query.addOrderBy(field, direction);
    return this;
  }

  groupBy(fields: string[]): QueryBuilder {
    console.log(`[Builder] GROUP BY ${fields.join(', ')}`);
    this.query.setGroupBy(fields);
    return this;
  }

  having(condition: string): QueryBuilder {
    console.log(`[Builder] HAVING ${condition}`);
    this.query.setHaving(condition);
    return this;
  }

  limit(count: number): QueryBuilder {
    console.log(`[Builder] LIMIT ${count}`);
    this.query.setLimit(count);
    return this;
  }

  offset(count: number): QueryBuilder {
    console.log(`[Builder] OFFSET ${count}`);
    this.query.setOffset(count);
    return this;
  }

  build(): Query {
    const result = this.query;
    this.reset(); // Reset for next build
    return result;
  }
}

