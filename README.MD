# Chirpy

Chirpy is a REST API for a simple microblogging platform, built with Go and PostgreSQL. It allows users to create accounts, authenticate, publish short messages (chirps), and manage their content.

The project focuses on backend development concepts, including HTTP routing, database operations, authentication, authorization, and API design.

## Features

- **User Management** — Create accounts, log in, and update user credentials.
- **Authentication** — JWT-based access tokens and refresh token management.
- **Password Security** — Password hashing using Argon2id.
- **Chirp Management** — Create, retrieve, list, and delete chirps.
- **Content Validation** — Enforce a 140-character limit and filter inappropriate words.
- **Database Integration** — PostgreSQL with SQLC-generated type-safe queries.
- **Database Migrations** — Schema management using Goose.
- **Webhook Integration** — Handle Polka webhook events to upgrade users to Chirpy Red.
- **Metrics** — Track file server requests through middleware.

## Tech Stack

| Technology | Purpose |
| --- | --- |
| Go | Backend development |
| PostgreSQL | Relational database |
| SQLC | Type-safe SQL code generation |
| Goose | Database migrations |
| JWT | Authentication |
| Argon2id | Password hashing |
| UUID | Unique identifiers |

## Getting Started

### Prerequisites

- Go 1.26.2 or newer
- PostgreSQL
- Goose CLI

### Installation

Clone the repository:

\`\`\`bash
git clone https://github.com/niki-durak/chirpy.git
cd chirpy
\`\`\`

### Environment Variables

Create a `.env` file in the project root:

\`\`\`env
DB_URL=postgres://username:password@localhost:5432/chirpy?sslmode=disable
PLATFORM=dev
SECRET=your-jwt-secret
POLKA_KEY=your-polka-api-key
\`\`\`

| Variable | Description |
| --- | --- |
| `DB_URL` | PostgreSQL connection string |
| `PLATFORM` | Application environment. Set to `dev` to enable the development reset endpoint. |
| `SECRET` | Secret key used for JWT signing and validation |
| `POLKA_KEY` | API key used to authenticate Polka webhooks |

### Database Setup

Create a PostgreSQL database and run the migrations:

\`\`\`bash
goose -dir sql/schema postgres "$DB_URL" up
\`\`\`

### Run the Application

\`\`\`bash
go run .
\`\`\`

The server starts on:

\`\`\`
http://localhost:8080
\`\`\`

Check the server health:

\`\`\`bash
curl http://localhost:8080/api/healthz
\`\`\`

Expected response:

\`\`\`
OK
\`\`\`

## API Endpoints

### Health & Administration

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/healthz` | Check API availability |
| GET | `/admin/metrics` | Display file server request metrics |
| POST | `/admin/reset` | Delete all users (development only) |

### Users & Authentication

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/users` | Register a new user |
| POST | `/api/login` | Authenticate a user |
| PUT | `/api/users` | Update user credentials |
| POST | `/api/refresh` | Generate a new access token |
| POST | `/api/revoke` | Revoke a refresh token |

### Chirps

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/chirps` | Retrieve all chirps |
| GET | `/api/chirps/{chirpID}` | Retrieve a specific chirp |
| POST | `/api/chirps` | Create a new chirp |
| DELETE | `/api/chirps/{chirpID}` | Delete a chirp |

### Webhooks

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/polka/webhooks` | Handle Polka webhook events |

## Authentication

Protected endpoints use Bearer token authentication.

Include the access token in the `Authorization` header:

\`\`\`http
Authorization: Bearer <access_token>
\`\`\`

The authentication system uses two types of tokens:

- **Access Token:** A JWT valid for one hour.
- **Refresh Token:** A randomly generated token stored in PostgreSQL, valid for 60 days.

Refresh tokens can be used to obtain new access tokens and can also be revoked.

Passwords are hashed using Argon2id before being stored in the database.

## Example Requests

### Register a User

\`\`\`http
POST /api/users
Content-Type: application/json

{
    "email": "user@example.com",
    "password": "password123"
}
\`\`\`

### Log In

\`\`\`http
POST /api/login
Content-Type: application/json

{
    "email": "user@example.com",
    "password": "password123"
}
\`\`\`

### Create a Chirp

\`\`\`http
POST /api/chirps
Authorization: Bearer <access_token>
Content-Type: application/json

{
    "body": "Hello, Chirpy!"
}
\`\`\`

Chirps cannot exceed 140 characters.

The application also filters specific inappropriate words (`kerfuffle`, `sharbert`, and `fornax`), replacing them with asterisks.

### Delete a Chirp

\`\`\`http
DELETE /api/chirps/{chirpID}
Authorization: Bearer <access_token>
\`\`\`

Users can only delete chirps belonging to their own account.

## Project Structure

\`\`\`text
chirpy/
├── internal/
│   ├── auth/              # Authentication and token utilities
│   └── database/          # SQLC-generated database code
├── sql/
│   ├── queries/           # SQL queries
│   └── schema/            # Goose database migrations
├── main.go                # Application entry point and routing
├── middleware.go          # HTTP middleware and content filtering
├── handle_chirp.go        # Chirp and webhook handlers
├── handle_users.go        # User registration and login
├── handle_update_user.go  # User account updates
├── handle_refresh.go      # Access token refresh
├── handle_revoke.go       # Refresh token revocation
├── sqlc.yaml              # SQLC configuration
├── test.http              # Example HTTP requests
└── go.mod                 # Go dependencies
\`\`\`

## Testing

Run the test suite with:

\`\`\`bash
go test ./...
\`\`\`

The repository also includes a `test.http` file containing example HTTP requests for manual API testing.

## License

This project is available as a personal learning and portfolio project.