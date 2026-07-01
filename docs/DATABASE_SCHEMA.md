# Database Schema

The reporting engine uses a set of configuration tables to define how a report should be generated. Instead of hardcoding SQL queries, the application reads these configurations at runtime.

---

## report_templates

Stores the basic information about a report.

| Column | Type | Description |
|---------|------|-------------|
| id | UUID | Primary Key |
| name | VARCHAR | Report name |
| description | TEXT | Report description |
| base_table | VARCHAR | Main table used for report generation |
| is_active | BOOLEAN | Indicates whether the report is active |
| created_at | TIMESTAMP | Record creation time |
| updated_at | TIMESTAMP | Last update time |

---

## report_columns

Stores the columns that should be included in a report.

| Column | Type | Description |
|---------|------|-------------|
| id | UUID | Primary Key |
| report_template_id | UUID | References report_templates |
| table_name | VARCHAR | Table name |
| column_name | VARCHAR | Column name |
| alias | VARCHAR | Display name in the report |
| display_order | INT | Order of columns |
| is_visible | BOOLEAN | Whether the column should be displayed |

---

## report_joins

Defines relationships between multiple tables.

| Column | Type | Description |
|---------|------|-------------|
| id | UUID | Primary Key |
| report_template_id | UUID | References report_templates |
| join_type | VARCHAR | INNER, LEFT, RIGHT |
| left_table | VARCHAR | Source table |
| left_column | VARCHAR | Source column |
| right_table | VARCHAR | Destination table |
| right_column | VARCHAR | Destination column |

---

## report_filters

Stores the filters supported by a report.

| Column | Type | Description |
|---------|------|-------------|
| id | UUID | Primary Key |
| report_template_id | UUID | References report_templates |
| column_name | VARCHAR | Filter column |
| operator | VARCHAR | =, >, <, BETWEEN, LIKE, IN |
| data_type | VARCHAR | string, number, date |

---

## report_sorts

Stores the default sorting configuration.

| Column | Type | Description |
|---------|------|-------------|
| id | UUID | Primary Key |
| report_template_id | UUID | References report_templates |
| column_name | VARCHAR | Sort column |
| direction | VARCHAR | ASC or DESC |

---

## Sample Data Table

For this assignment, an `employees` table is used as the source table.

| Column | Type |
|---------|------|
| id | SERIAL |
| name | VARCHAR |
| salary | NUMERIC |

---

## Relationships

```
report_templates
        |
        | 1
        |
        |------< report_columns
        |
        |------< report_joins
        |
        |------< report_filters
        |
        |------< report_sorts
```

---

## Design Notes

- Each report is identified by a unique template.
- A report can contain multiple columns.
- Multiple joins can be configured for a report.
- Filters and sorting are configurable without changing the application code.
- The reporting engine is independent of business tables. Any table can be used as the base table by updating the configuration.