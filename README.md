# Agnos Hospital Middleware

A Hospital Middleware API built with Go and Gin Framework that allows hospital staff to search and display patient information from Hospital Information Systems (HIS).

## Architecture

```
┌─────────┐     ┌─────────┐     ┌────────────┐
│  Nginx   │────▶│  Go API  │────▶│ PostgreSQL │
│ (port 80)│     │(port 8080)│    │ (port 5432)│
└─────────┘     └─────────┘     └────────────┘
```

The application follows a clean layered architecture:

- **Handler** → HTTP request/response handling
- **Service** → Business logic (authentication, search)
- **Repository** → Database operations
- **Middleware** → JWT authentication

## Tech Stack

- **Language**: Go 1.22
- **Framework**: Gin
- **Database**: PostgreSQL 16
- **ORM**: GORM
- **Auth**: JWT (golang-jwt/jwt/v5) + bcrypt
- **Proxy**: Nginx
- **Container**: Docker & Docker Compose

## Project Structure

```
├── cmd/server/main.go          # Application entrypoint
├── internal/
│   ├── config/                 # Environment configuration
│   ├── database/               # DB connection & migrations
│   ├── handler/                # HTTP handlers + tests
│   ├── middleware/             # JWT auth middleware
│   ├── model/                  # Data models & DTOs
│   ├── repository/             # Database operations
│   ├── router/                 # Route definitions
│   └── service/                # Business logic
├── nginx/nginx.conf            # Nginx reverse proxy config
├── Dockerfile                  # Multi-stage Go build
├── docker-compose.yml          # Full stack setup
└── README.md
```

## Quick Start

### Using Docker Compose (Recommended)

```bash
docker compose up --build
```

This starts:

- **Nginx** on port 80 (reverse proxy)
- **Go API** on port 8080
- **PostgreSQL** on port 5432

### Local Development

```bash
# Ensure PostgreSQL is running locally
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=hospital_middleware

go run ./cmd/server
```

## API Documentation

### 1. Create Staff — `POST /staff/create`

Register a new hospital staff member.

```bash
curl -X POST http://localhost/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "username": "nurse_a",
    "password": "securepassword123",
    "hospital": "hospital-a"
  }'
```

**Response (201):**

```json
{
  "id": "uuid",
  "username": "nurse_a",
  "hospital": "hospital-a"
}
```

### 2. Staff Login — `POST /staff/login`

Authenticate and receive a JWT token.

```bash
curl -X POST http://localhost/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "nurse_a",
    "password": "securepassword123"
  }'
```

**Response (200):**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### 3. Search Patients — `GET /patient/search`

Search for patients (requires JWT). Staff can only see patients from their own hospital.

```bash
curl http://localhost/patient/search?national_id=1234567890123 \
  -H "Authorization: Bearer <token>"
```

**Query Parameters** (all optional):
| Parameter | Description |
|-----------|-------------|
| national_id | Patient's national ID |
| passport_id | Patient's passport ID |
| first_name | First name (partial match) |
| middle_name | Middle name (partial match) |
| last_name | Last name (partial match) |
| date_of_birth | Date of birth (YYYY-MM-DD) |
| phone_number | Phone number |
| email | Email address |

**Response (200):**

```json
{
  "patients": [
    {
      "id": "2a173aea-44f7-4974-81cc-143c4f6e82e1",
      "first_name_th": "สมหญิง",
      "middle_name_th": "",
      "last_name_th": "รักดี",
      "first_name_en": "Somying",
      "middle_name_en": "",
      "last_name_en": "Rakdee",
      "date_of_birth": "1985-05-15",
      "patient_hn": "HN-002",
      "national_id": "",
      "passport_id": "AB1234567",
      "phone_number": "0898765432",
      "email": "somying@example.com",
      "gender": "F"
    }
  ]
}
```

## Running Tests

```bash
go test ./... -v -cover
```

## Environment Variables

| Variable    | Default              | Description         |
| ----------- | -------------------- | ------------------- |
| DB_HOST     | localhost            | PostgreSQL host     |
| DB_PORT     | 5432                 | PostgreSQL port     |
| DB_USER     | postgres             | PostgreSQL user     |
| DB_PASSWORD | postgres             | PostgreSQL password |
| DB_NAME     | hospital_middleware  | Database name       |
| JWT_SECRET  | agnos-dev-secret-key | JWT signing secret  |
| SERVER_PORT | 8080                 | API server port     |

## Architectural Decisions

### Handling External Data (Hospital A API)

A key architectural consideration for this middleware is how to handle the patient data fetched from external sources (e.g., Hospital A API).

**Decision:** The system is designed to seamlessly merge external API data on the fly. However, for production scalability, **storing this external data in the local database** is recommended over storing it in flat files (JSON/CSV).

**Why a Database Table is preferred over Files:**

1. **Performance & Searchability:** Querying local database tables allows for advanced SQL queries (like partial name matching with `ILIKE`). Flat files require loading entirely into memory to search.
2. **Reliability:** Caching external API responses in the database ensures the middleware remains functional even if the external Hospital API goes offline.
3. **Concurrency:** Databases handle thousands of concurrent read/write locks gracefully. Flat file caches often suffer from race conditions or lock errors under heavy concurrent load.

**Implementation Strategy (Read-Through Cache):**
If this system were to be expanded, the ideal pattern would be:

1. Search the local database first.
2. On cache miss (or if data is stale), fetch from the external API.
3. Save/Update the fetched data directly into the database.
4. Return the consolidated results.

### External Hospital API Integration

The middleware integrates with the external Hospital A HIS (Hospital Information System) API
at `GET /api/hospital-a/patient/search/{id}`.

**Design Decision: No hospital-scoping on the external API call**

When a staff member searches by `national_id` or `passport_id`, the middleware calls the
external Hospital A API regardless of which hospital the staff member belongs to.

**Rationale:**

- The external HIS API is a shared upstream data source used to retrieve patient records.
  It is not a restricted internal resource — it is a federated lookup service.
- Hospital-level access control is already fully enforced by the local database query:
  `WHERE hospital = '<staff_hospital>'`. A nurse from Hospital B will only ever see
  patients belonging to Hospital B in the final results.
- The external API result is only appended to the response if the patient is **not already
  found** in the local database. If the external API returns a patient that doesn't belong
  to the staff member's hospital, that data would not be in the local DB and thus correctly
  stays out of scope.

**Security Summary:**

```
Authenticated Staff → Search → Local DB (hospital-scoped) + External HIS API (shared)
                                    ↓                              ↓
                              Results scoped               External results merged
                              to staff's hospital          only if not already found
```
