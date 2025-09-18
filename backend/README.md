# Go Authentication API

A production-ready authentication API built with Go, following best practices and clean architecture principles.

## Features

- **Authentication**: Register, Login, Logout with JWT tokens
- **Security**: Password hashing with bcrypt, JWT-based authentication
- **Database**: PostgreSQL with automated migrations
- **Logging**: Structured logging with Logrus
- **CORS**: Configurable CORS support
- **Docker**: Containerized application with Docker Compose
- **Clean Architecture**: Well-organized codebase with separation of concerns

## Project Structure

```
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── api/             # HTTP layer
│   │   ├── handlers/    # HTTP handlers
│   │   ├── middleware/  # HTTP middleware
│   │   └── routes/      # Route definitions
│   ├── config/          # Configuration management
│   ├── database/        # Database connection and migrations
│   ├── domain/          # Business logic
│   │   ├── models/      # Domain models
│   │   └── services/    # Business services
│   ├── repository/      # Data access layer
│   ├── logger/          # Logging configuration
│   └── utils/           # Utility functions
├── migrations/          # Database migrations
├── .env.example         # Environment variables example
├── docker-compose.yml   # Docker Compose configuration
└── Dockerfile           # Docker image definition
```

## Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL (or use Docker Compose)
- Git

### Installation

1. Clone the repository:

```bash
git clone https://github.com/mrizkyrn/recab/backend.git
cd go-service-boilerplate
```

2. Copy environment file:

```bash
cp .env.example .env
```

3. Update the `.env` file with your configuration.

### Running with Docker Compose (Recommended)

```bash
# Start PostgreSQL and the application
docker-compose up -d

# View logs
docker-compose logs -f app
```

### Running Locally

1. Install dependencies:

```bash
go mod tidy
```

2. Start PostgreSQL database or use Docker:

```bash
docker run --name postgres -e POSTGRES_PASSWORD=password -e POSTGRES_DB=auth_api -p 5432:5432 -d postgres:15-alpine
```

3. Run the application:

```bash
go run cmd/api/main.go
```

## API Endpoints

### Authentication

#### Register

```bash
POST /api/v1/auth/register
Content-Type: application/json

{
  "username": "johndoe",
  "full_name": "John Doe",
  "password": "password123"
}
```

#### Login

```bash
POST /api/v1/auth/login
Content-Type: application/json

{
  "username": "johndoe",
  "password": "password123"
}
```

#### Get Profile (Protected)

```bash
GET /api/v1/auth/me
Authorization: Bearer <jwt_token>
```

#### Logout (Protected)

```bash
POST /api/v1/auth/logout
Authorization: Bearer <jwt_token>
```

### Health Check

```bash
GET /health
```

## Configuration

All configuration is handled through environment variables. See `.env.example` for all available options.

Key configurations:

- `PORT`: Server port (default: 8080)
- `ENV`: Environment (development/production)
- `DB_*`: Database connection settings
- `JWT_SECRET`: JWT signing secret
- `JWT_EXPIRES_IN`: JWT token expiration time
- `CORS_ORIGINS`: Allowed CORS origins

## Database Migrations

Migrations are automatically run when the application starts. Migration files are located in the `migrations/` directory.

To create new migrations, follow the naming convention:

- `000002_migration_name.up.sql` - for applying the migration
- `000002_migration_name.down.sql` - for rolling back the migration

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o bin/server cmd/api/main.go
```

### Docker Build

```bash
docker build -t auth-api .
```

## Architecture

This project follows Clean Architecture principles:

1. **Domain Layer** (`internal/domain/`): Contains business logic and entities
2. **Repository Layer** (`internal/repository/`): Data access abstraction
3. **API Layer** (`internal/api/`): HTTP handlers and routing
4. **Infrastructure** (`internal/database/`, `internal/logger/`): External concerns

## Security Features

- Password hashing using bcrypt
- JWT-based authentication
- CORS protection
- Request validation
- Structured error handling
- Secure headers

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

This project is licensed under the MIT License.
