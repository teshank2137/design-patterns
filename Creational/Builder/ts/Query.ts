/**
 * Product: SQL Query
 * The complex object that will be built by the Builder
 */
export class Query {
  private selectFields: string[] = [];
  private fromTable: string = '';
  private whereConditions: Array<{ field: string; operator: string; value: any }> = [];
  private joins: Array<{ type: string; table: string; condition: string }> = [];
  private orderBy: Array<{ field: string; direction: 'ASC' | 'DESC' }> = [];
  private groupBy: string[] = [];
  private having: string = '';
  private limitValue: number | null = null;
  private offsetValue: number | null = null;
  private distinct: boolean = false;

  // Getters
  getSelectFields(): string[] {
    return this.selectFields;
  }

  getFromTable(): string {
    return this.fromTable;
  }

  getWhereConditions(): Array<{ field: string; operator: string; value: any }> {
    return this.whereConditions;
  }

  getJoins(): Array<{ type: string; table: string; condition: string }> {
    return this.joins;
  }

  getOrderBy(): Array<{ field: string; direction: 'ASC' | 'DESC' }> {
    return this.orderBy;
  }

  getGroupBy(): string[] {
    return this.groupBy;
  }

  getHaving(): string {
    return this.having;
  }

  getLimit(): number | null {
    return this.limitValue;
  }

  getOffset(): number | null {
    return this.offsetValue;
  }

  isDistinct(): boolean {
    return this.distinct;
  }

  // Setters (used by Builder)
  setSelectFields(fields: string[]): void {
    this.selectFields = fields;
  }

  setFromTable(table: string): void {
    this.fromTable = table;
  }

  addWhereCondition(field: string, operator: string, value: any): void {
    this.whereConditions.push({ field, operator, value });
  }

  addJoin(type: string, table: string, condition: string): void {
    this.joins.push({ type, table, condition });
  }

  addOrderBy(field: string, direction: 'ASC' | 'DESC'): void {
    this.orderBy.push({ field, direction });
  }

  setGroupBy(fields: string[]): void {
    this.groupBy = fields;
  }

  setHaving(condition: string): void {
    this.having = condition;
  }

  setLimit(limit: number): void {
    this.limitValue = limit;
  }

  setOffset(offset: number): void {
    this.offsetValue = offset;
  }

  setDistinct(distinct: boolean): void {
    this.distinct = distinct;
  }

  /**
   * Build the final SQL query string
   */
  toSQL(): string {
    let sql = '';

    // SELECT clause
    if (this.distinct) {
      sql += 'SELECT DISTINCT ';
    } else {
      sql += 'SELECT ';
    }

    if (this.selectFields.length === 0) {
      sql += '*';
    } else {
      sql += this.selectFields.join(', ');
    }

    // FROM clause
    if (this.fromTable) {
      sql += ` FROM ${this.fromTable}`;
    }

    // JOIN clauses
    for (const join of this.joins) {
      sql += ` ${join.type} JOIN ${join.table} ON ${join.condition}`;
    }

    // WHERE clause
    if (this.whereConditions.length > 0) {
      sql += ' WHERE ';
      const conditions = this.whereConditions.map(cond => {
        const value = typeof cond.value === 'string' ? `'${cond.value}'` : cond.value;
        return `${cond.field} ${cond.operator} ${value}`;
      });
      sql += conditions.join(' AND ');
    }

    // GROUP BY clause
    if (this.groupBy.length > 0) {
      sql += ` GROUP BY ${this.groupBy.join(', ')}`;
    }

    // HAVING clause
    if (this.having) {
      sql += ` HAVING ${this.having}`;
    }

    // ORDER BY clause
    if (this.orderBy.length > 0) {
      sql += ' ORDER BY ';
      const orders = this.orderBy.map(order => `${order.field} ${order.direction}`);
      sql += orders.join(', ');
    }

    // LIMIT clause
    if (this.limitValue !== null) {
      sql += ` LIMIT ${this.limitValue}`;
    }

    // OFFSET clause
    if (this.offsetValue !== null) {
      sql += ` OFFSET ${this.offsetValue}`;
    }

    return sql + ';';
  }

  /**
   * Get a readable description of the query
   */
  getDescription(): string {
    const parts: string[] = [];
    
    if (this.distinct) parts.push('DISTINCT');
    if (this.selectFields.length > 0) parts.push(`SELECT: ${this.selectFields.join(', ')}`);
    if (this.fromTable) parts.push(`FROM: ${this.fromTable}`);
    if (this.joins.length > 0) parts.push(`JOINS: ${this.joins.length}`);
    if (this.whereConditions.length > 0) parts.push(`WHERE: ${this.whereConditions.length} conditions`);
    if (this.groupBy.length > 0) parts.push(`GROUP BY: ${this.groupBy.join(', ')}`);
    if (this.orderBy.length > 0) parts.push(`ORDER BY: ${this.orderBy.length} fields`);
    if (this.limitValue !== null) parts.push(`LIMIT: ${this.limitValue}`);
    if (this.offsetValue !== null) parts.push(`OFFSET: ${this.offsetValue}`);

    return parts.join(' | ');
  }
}

