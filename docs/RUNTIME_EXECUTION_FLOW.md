# Runtime Execution Flow

This document explains how a report request is processed from the moment it reaches the application until the final response is returned.

---

## Step 1 - Client Request

The client sends an HTTP request to execute a report.

Example:

POST

```
/reports/{reportId}/execute
```

Request Body

```json
{
    "page":1,
    "size":10,
    "sort_by":"name",
    "order":"ASC",
    "filters":[]
}
```

---

## Step 2 - Router

The Chi router receives the request and forwards it to the Report Handler.

```
Client
    |
    |
Chi Router
```

---

## Step 3 - Report Handler

The handler performs the following tasks:

- Reads the report ID from the URL.
- Parses the request body.
- Validates the request.
- Calls the Report Service.

```
Router
    |
    |
Report Handler
```

---

## Step 4 - Report Service

The service coordinates the report generation process.

It performs the following operations:

- Load report template.
- Load report columns.
- Load report joins.
- Load sorting configuration.
- Build SQL query.
- Execute the generated query.

```
Report Service
        |
        |
        +------ Repository
        |
        +------ Query Builder
```

---

## Step 5 - Repository

The repository reads report configuration from PostgreSQL.

Configuration tables:

- report_templates
- report_columns
- report_joins
- report_filters
- report_sorts

---

## Step 6 - Dynamic Query Builder

The Query Builder creates the SQL query dynamically.

Example:

```sql
SELECT
employees.id AS employee_id,
employees.name AS employee_name,
employees.salary AS salary
FROM employees
ORDER BY name ASC
LIMIT 10 OFFSET 0;
```

The SQL query is generated using report configuration instead of hardcoded queries.

---

## Step 7 - Query Execution

The generated SQL is executed using PostgreSQL.

The result is returned as:

```go
[]map[string]any
```

This allows the service to support different report structures without creating separate models for every report.

---

## Step 8 - Response Formatting

Depending on the request, the response is converted into one of the following formats:

- JSON
- CSV
- Excel (.xlsx)

---

## Complete Flow

```
                Client
                   |
                   v
             Chi Router
                   |
                   v
            Report Handler
                   |
                   v
            Report Service
          /                 \
         v                   v
Repository          Query Builder
         \                 /
          \               /
           v             v
            PostgreSQL
                 |
                 v
        JSON / CSV / Excel
```

---

## Notes

- SQL queries are generated dynamically.
- Parameterized queries are used to avoid SQL injection.
- Report definitions are stored in the database, making it easy to add new reports without changing the application code.
- The same execution flow is used for all reports, making the solution reusable and scalable.