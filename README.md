# Inventory Management API

A RESTful inventory management API built with [Go](https://go.dev/), [Gin](https://github.com/gin-gonic/gin), [GORM](https://gorm.io/), and PostgreSQL. Includes Swagger UI for interactive API documentation and a token-bucket rate limiter on API routes.

## Features

- Full CRUD for inventory items
- Query filtering (by name, minimum stock, maximum price) and sorting
- Token-bucket rate limiting (burst of 5, refills at 1 token/second) on `/api/v1/*` routes
- Auto-migration and database seeding with 20 sample items on first run
- Swagger UI at `/swagger/index.html`

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- PostgreSQL running locally

## Setup

1. Clone the repository.

2. Install dependencies:

```bash
go mod tidy
```

3. Create a PostgreSQL database named `inventory` (or adjust the connection string in `main.go`):

```sql
CREATE DATABASE inventory;
```

4. The DSN in `main.go` defaults to:

```
host=localhost user=postgres password=postgres dbname=inventory port=5432 sslmode=disable TimeZone=Europe/Zurich
```

Update it to match your local PostgreSQL credentials if needed.

## Running the server

```bash
go run main.go
```

The server starts on port `8080`. On first run it auto-migrates the schema and seeds the database with 20 sample items.

## API Reference

Base path: `/api/v1`

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/items` | List all items (supports filtering & sorting) |
| `GET` | `/items/:id` | Get a single item by ID |
| `POST` | `/items` | Create a new item |
| `PUT` | `/items/:id` | Update an existing item |
| `DELETE` | `/items/:id` | Delete an item |

### Item schema

```json
{
  "id":    "string (UUID, auto-generated)",
  "name":  "string",
  "stock": "integer",
  "price": "number"
}
```

### Query parameters for `GET /items`

| Parameter | Type | Description |
|-----------|------|-------------|
| `name` | string | Partial, case-insensitive name filter |
| `minStock` | integer | Only return items with stock ≥ value |
| `maxPrice` | number | Only return items with price ≤ value |
| `sortBy` | string | Sort field: `name`, `stock`, or `price` |
| `sortOrder` | string | `asc` (default) or `desc` |

### Rate limiting

API routes are protected by a token-bucket limiter. Exceeding the rate returns HTTP `429 Too Many Requests`.

## Interactive docs (Swagger UI)

With the server running, open:

```
http://localhost:8080/swagger/index.html
```

To regenerate the Swagger docs after changing annotations:

```bash
swag init
```

## Project structure

```
.
├── main.go          # Application entry point, models, handlers
├── go.mod
├── docs/
│   ├── docs.go      # Auto-generated Swagger spec (Go)
│   ├── swagger.json # Auto-generated Swagger spec (JSON)
│   └── swagger.yaml # Auto-generated Swagger spec (YAML)
└── README.md
```
