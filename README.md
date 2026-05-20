## IMPORTANT DISCLAIMER

This was a guided project from [boot.dev](https://www.boot.dev). It is a learning-focused backend API built around idiomatic Go HTTP handlers, PostgreSQL persistence, generated database queries, and explicit authentication flows. The code is intentionally simple and framework-light, using Go's standard `net/http` router patterns. This README.md was generated with ChatGPT.

# Chirpy API 

Chirpy is a small Go HTTP server that powers a Twitter/X-style microblogging API. It supports user registration and login, JWT-based authentication, refresh tokens, chirp creation and deletion, admin metrics, and a webhook endpoint for upgrading users to Chirpy Red.

## Features

* Static file server under `/app/`
* Health check endpoint
* User registration and profile updates
* Password hashing for stored credentials
* JWT access token authentication
* Refresh token creation, refresh, and revocation
* Create, list, filter, sort, retrieve, and delete chirps
* 140-character chirp validation
* Basic profanity filtering for chirp bodies
* Admin metrics for static file visits
* Dev-only reset endpoint
* Polka webhook endpoint for upgrading users to Chirpy Red
* PostgreSQL database access through generated query methods

## Tech Stack

* Go
* PostgreSQL
* `net/http`
* `database/sql`
* `lib/pq` PostgreSQL driver
* `godotenv` for local environment variables
* UUIDs via `github.com/google/uuid`
* Internal auth and database packages

## Project Structure

```text
.
├── admin.go        # Admin metrics, reset handler, and file server metrics middleware
├── chirps.go       # Chirp creation, listing, retrieval, deletion, sorting, filtering, and cleaning
├── main.go         # Server setup, config, routes, and response model structs
├── readiness.go    # Health check handler
├── responses.go    # JSON response and error helper functions
├── users.go        # User registration, login, token refresh/revoke, profile updates, and webhooks
└── internal/
    ├── auth/       # Authentication helpers: JWTs, bearer/API key parsing, password hashing
    └── database/   # Generated database query layer
```

> Note: the `internal/auth`, `internal/database`, SQL schema, migrations, and query files are referenced by this app but are not included in the provided files.

## Environment Variables

Create a `.env` file in the project root:

```env
DB_URL=postgres://username:password@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
JWT_SECRET=your-jwt-secret
POLKA_KEY=your-polka-api-key
```

| Variable     | Description                                             |
| ------------ | ------------------------------------------------------- |
| `DB_URL`     | PostgreSQL connection string                            |
| `PLATFORM`   | Runtime environment. Use `dev` to enable `/admin/reset` |
| `JWT_SECRET` | Secret used to sign and validate JWT access tokens      |
| `POLKA_KEY`  | API key used to authorize Polka webhook requests        |

## Running Locally

```bash
go mod tidy
go run .
```

The server runs on:

```text
http://localhost:8080
```

## API Endpoints

### Health Check

#### `GET /api/healthz`

Returns `200 OK` if the server is running.

```text
OK
```

---

## Users & Authentication

### Create User

#### `POST /api/users`

Creates a new user.

Request body:

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response: `201 Created`

```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "email": "user@example.com",
  "is_chirpy_red": false
}
```

### Login

#### `POST /api/login`

Authenticates a user and returns an access token and refresh token.

Request body:

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

Response: `200 OK`

```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "email": "user@example.com",
  "is_chirpy_red": false,
  "token": "jwt-access-token",
  "refresh_token": "refresh-token"
}
```

### Update User

#### `PUT /api/users`

Updates the authenticated user's email and password.

Requires a JWT access token:

```http
Authorization: Bearer <jwt-access-token>
```

Request body:

```json
{
  "email": "new-email@example.com",
  "password": "new-password123"
}
```

Response: `200 OK`

```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "email": "new-email@example.com",
  "is_chirpy_red": false
}
```

### Refresh Access Token

#### `POST /api/refresh`

Creates a new JWT access token from a valid refresh token.

```http
Authorization: Bearer <refresh-token>
```

Response: `200 OK`

```json
{
  "token": "new-jwt-access-token"
}
```

### Revoke Refresh Token

#### `POST /api/revoke`

Revokes a refresh token.

```http
Authorization: Bearer <refresh-token>
```

Response: `204 No Content`

---

## Chirps

### Create Chirp

#### `POST /api/chirps`

Creates a new chirp for the authenticated user.

Requires a JWT access token:

```http
Authorization: Bearer <jwt-access-token>
```

Request body:

```json
{
  "body": "Hello, Chirpy!"
}
```

Rules:

* Chirps must not be empty.
* Chirps must be 140 characters or fewer.
* The words `kerfuffle`, `sharbert`, and `fornax` are replaced with `****`.

Response: `201 Created`

```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "body": "Hello, Chirpy!",
  "user_id": "uuid"
}
```

### Get All Chirps

#### `GET /api/chirps`

Returns all chirps.

Response: `200 OK`

```json
[
  {
    "id": "uuid",
    "created_at": "timestamp",
    "updated_at": "timestamp",
    "body": "Hello, Chirpy!",
    "user_id": "uuid"
  }
]
```

Optional query parameters:

| Parameter   | Description                                                      |
| ----------- | ---------------------------------------------------------------- |
| `author_id` | Filter chirps by user ID                                         |
| `sort`      | Use `desc` for newest-first sorting. Defaults to ascending order |

Examples:

```bash
curl "http://localhost:8080/api/chirps?author_id=<user-id>"
curl "http://localhost:8080/api/chirps?sort=desc"
```

### Get Chirp by ID

#### `GET /api/chirps/{id}`

Returns a single chirp by UUID.

Response: `200 OK`

```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "body": "Hello, Chirpy!",
  "user_id": "uuid"
}
```

### Delete Chirp

#### `DELETE /api/chirps/{id}`

Deletes a chirp owned by the authenticated user.

Requires a JWT access token:

```http
Authorization: Bearer <jwt-access-token>
```

Response: `204 No Content`

If the chirp belongs to another user, the API returns `403 Forbidden`.

---

## Webhooks

### Upgrade User to Chirpy Red

#### `POST /api/polka/webhooks`

Handles Polka webhook events. Only the `user.upgraded` event upgrades a user to Chirpy Red. Other event types return `204 No Content` without changing data.

Requires API key authorization:

```http
Authorization: ApiKey <polka-api-key>
```

Request body:

```json
{
  "event": "user.upgraded",
  "data": {
    "user_id": "uuid"
  }
}
```

Response: `204 No Content`

---

## Admin Endpoints

### Metrics

#### `GET /admin/metrics`

Returns a simple HTML page showing how many times the static file server has been visited.

Response: `200 OK`

```html
<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited 10 times!</p>
  </body>
</html>
```

### Reset

#### `POST /admin/reset`

Resets file server hit metrics and deletes users from the database.

This endpoint only works when:

```env
PLATFORM=dev
```

Response: `200 OK`

```text
Hits reset to 0. Users reset
```

In non-dev environments, this endpoint returns `403 Forbidden`.

---

## Static File Server

Static files are served from the project root under:

```text
/app/
```

Requests to `/app/` increment the admin file server hit counter.

## Error Responses

Errors are returned as JSON:

```json
{
  "error": "Error message"
}
```

Common status codes:

| Status | Meaning                           |
| ------ | --------------------------------- |
| `400`  | Bad request or invalid input      |
| `401`  | Missing or invalid authentication |
| `403`  | Authenticated but not allowed     |
| `404`  | Resource not found                |
| `500`  | Internal server error             |

## Example Workflow

Create a user:

```bash
curl -X POST http://localhost:8080/api/users \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Login:

```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

Create a chirp:

```bash
curl -X POST http://localhost:8080/api/chirps \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <jwt-access-token>" \
  -d '{"body":"Hello from Chirpy!"}'
```

Get chirps:

```bash
curl http://localhost:8080/api/chirps
```

Delete a chirp:

```bash
curl -X DELETE http://localhost:8080/api/chirps/<chirp-id> \
  -H "Authorization: Bearer <jwt-access-token>"
```
