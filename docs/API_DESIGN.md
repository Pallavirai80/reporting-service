# API Design

The service exposes REST APIs for health monitoring and report execution. Reports can be returned as JSON, CSV, or Excel based on the request.

---

# Base URL

```
http://localhost:8080
```

---

# 1. Health Check

## Endpoint

```
GET /health
```

### Purpose

Checks whether the application is running.

### Response

```json
{
    "status": "UP"
}
```

---

# 2. Execute Report

## Endpoint

```
POST /reports/{reportId}/execute
```

### Description

Executes a report using the report configuration stored in the database.

### Path Parameter

| Name | Type | Description |
|------|------|-------------|
| reportId | UUID | Unique Report Template ID |

Example

```
11111111-1111-1111-1111-111111111111
```

---

### Request Body

```json
{
    "page": 1,
    "size": 10,
    "sort_by": "name",
    "order": "ASC",
    "filters": []
}
```

### Request Fields

| Field | Description |
|---------|-------------|
| page | Page number |
| size | Number of records per page |
| sort_by | Column used for sorting |
| order | ASC or DESC |
| filters | Runtime filters |

---

### Successful Response

```json
{
    "data": [
        {
            "employee_id": 2,
            "employee_name": "Alice",
            "salary": 60000
        },
        {
            "employee_id": 3,
            "employee_name": "Bob",
            "salary": 70000
        }
    ]
}
```

---

# 3. CSV Export

## Endpoint

```
POST /reports/{reportId}/execute?format=csv
```

### Description

Returns the report as a CSV file.

### Response

```
employee_id,employee_name,salary
2,Alice,60000
3,Bob,70000
1,John,50000
```

---

# 4. Excel Export

## Endpoint

```
POST /reports/{reportId}/execute?format=xlsx
```

### Description

Downloads the report as an Excel (.xlsx) file.

---

# HTTP Status Codes

| Status Code | Meaning |
|-------------|---------|
| 200 | Success |
| 400 | Invalid Request |
| 404 | Report Template Not Found |
| 500 | Internal Server Error |

---

# Example Flow

```
Client
   |
   | POST /reports/{id}/execute
   |
   v
Handler
   |
   v
Service
   |
   v
Repository
   |
   v
PostgreSQL
   |
   v
JSON / CSV / Excel Response
```