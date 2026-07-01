# Reporting / MIS Service

A generic configuration-driven reporting engine built using Golang, PostgreSQL and the Chi framework.

## Features

- Dynamic report generation
- Configuration-driven report templates
- Dynamic SQL Query Builder
- Runtime filtering
- Sorting
- Pagination
- CSV Export
- Excel Export
- PostgreSQL
- Clean Architecture

---

## Tech Stack

- Golang
- PostgreSQL
- Chi Router
- pgx
- Excelize

---

## Project Structure

```
cmd/
internal/
migrations/
docs/
```

---

## Run the Project

Clone the project

```
git clone <repository-url>
```

Install dependencies

```
go mod tidy
```

Run the server

```
go run ./cmd/server
```

---

## APIs

Health Check

```
GET /health
```

Execute Report

```
POST /reports/{id}/execute
```

CSV Export

```
POST /reports/{id}/execute?format=csv
```

Excel Export

```
POST /reports/{id}/execute?format=xlsx
```

---

## Sample Report Request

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

## Documentation

The `docs` folder contains:

- High Level Design
- Database Schema
- API Design
- Runtime Execution Flow
- Dynamic Query Builder
- Error Handling and Logging Strategy