# High Level Design (HLD)

## Overview

The Reporting/MIS Service is a generic reporting framework built using Golang, PostgreSQL, and the Chi framework.

Instead of writing SQL queries for every report, the application stores report configuration in database tables. At runtime, the service reads the configuration, builds the SQL query dynamically, executes it, and returns the result in JSON, CSV, or Excel format.

This makes it easy to introduce new reports without changing the application code.

---

## Objectives

- Build reports dynamically using configuration.
- Support multiple tables and joins.
- Allow runtime filtering, sorting, and pagination.
- Export reports in JSON, CSV, and Excel.
- Keep the solution reusable and easy to extend.

---

## Technology Stack

| Component | Technology |
|-----------|------------|
| Language | Golang |
| Database | PostgreSQL |
| Router | Chi |
| Database Driver | pgx |
| Excel Export | Excelize |
| CSV Export | encoding/csv |

---

## System Architecture

```
                 +------------------+
                 |      Client      |
                 +------------------+
                          |
                          |
                    HTTP Request
                          |
                          v
                 +------------------+
                 |   Chi Router     |
                 +------------------+
                          |
                          v
                 +------------------+
                 | Report Handler   |
                 +------------------+
                          |
                          v
                 +------------------+
                 | Report Service   |
                 +------------------+
                          |
          +---------------+---------------+
          |                               |
          v                               v
+----------------------+        +----------------------+
| Report Repository    |        | Dynamic Query Builder|
+----------------------+        +----------------------+
          |                               |
          +---------------+---------------+
                          |
                          v
                 +------------------+
                 |   PostgreSQL     |
                 +------------------+
                          |
                          v
                 +------------------+
                 | JSON / CSV / XLSX|
                 +------------------+
```

---

## Project Structure

```
cmd/
    server/

internal/
    config/
    database/
    dto/
    exporter/
    handler/
    logger/
    middleware/
    model/
    querybuilder/
    repository/
    router/
    service/

migrations/
docs/
```

---

## Main Components

### Config

Loads application configuration from the `.env` file.

### Router

Defines all API routes using the Chi router.

### Handler

Receives HTTP requests, validates input, and sends responses.

### Service

Contains the business logic. It loads report configuration, builds the SQL query, executes it, and returns the result.

### Repository

Responsible for all database operations like loading templates and executing generated SQL queries.

### Query Builder

Builds SQL queries dynamically based on report configuration and user input.

### Exporter

Converts report data into CSV or Excel format.

---

## Database Design

The reporting engine uses configuration tables.

- report_templates
- report_columns
- report_joins
- report_filters
- report_sorts

These tables describe how a report should be generated.

The actual business data (for example, `employees`) remains independent from the reporting engine.

---

## Request Flow

1. Client sends a request to execute a report.
2. Handler receives the request.
3. Service loads the report configuration.
4. Repository fetches template details from PostgreSQL.
5. Query Builder creates the SQL query.
6. Repository executes the generated query.
7. Data is returned to the service.
8. Depending on the requested format, the response is returned as JSON, CSV, or Excel.

---

## Security

- Parameterized queries are used to prevent SQL injection.
- Report configuration is stored in the database instead of hardcoding SQL.
- User input is validated before query execution.

---

## Scalability

The design is configuration-driven, so adding a new report only requires inserting new configuration into the database.

No code changes are needed for introducing a new report unless a completely new business requirement is introduced.

---

## Future Improvements

- Authentication and authorization
- Role-based report access
- Report scheduling
- Background report generation
- Caching for frequently used reports
- Support for multiple database connections