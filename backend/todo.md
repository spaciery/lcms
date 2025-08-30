// go.mod
module lcms-api

go 1.21

require (
	github.com/gofiber/fiber/v2 v2.52.4
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/meilisearch/meilisearch-go v0.26.3
	github.com/minio/minio-go/v7 v7.0.69
	golang.org/x/crypto v0.21.0
	gorm.io/driver/postgres v1.5.7
	gorm.io/gorm v1.25.10
)

require (
	github.com/andybalholm/brotli v1.1.0 // indirect
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jackc/pgpassfile v1.0.0 // indirect
	github.com/jackc/pgservicefile v0.0.0-20221227161230-091c0ba34f0a // indirect
	github.com/jackc/pgx/v5 v5.4.3 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/josharian/intern v1.0.0 // indirect
	github.com/klauspost/compress v1.17.8 // indirect
	github.com/klauspost/cpuid/v2 v2.2.7 // indirect
	github.com/mailru/easyjson v0.7.7 // indirect
	github.com/mattn/go-colorable v0.1.13 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-runewidth v0.0.15 // indirect
	github.com/minio/md5-simd v1.1.2 // indirect
	github.com/minio/sha256-simd v1.0.1 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/rs/xid v1.5.0 // indirect
	github.com/valyala/bytebufferpool v1.0.0 // indirect
	github.com/valyala/fasthttp v1.52.0 // indirect
	github.com/valyala/tcplisten v1.0.0 // indirect
	golang.org/x/net v0.22.0 // indirect
	golang.org/x/sys v0.18.0 // indirect
	golang.org/x/text v0.14.0 // indirect
)

---

// .env.example
PORT=3000

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=lcms

# Minio (Object Storage)
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minio
MINIO_SECRET_KEY=minio123
MINIO_USE_SSL=false

# Meilisearch
MEILI_HOST=http://localhost:7700
MEILI_MASTER_KEY=

# SMTP (MailHog for development)
SMTP_HOST=localhost
SMTP_PORT=1025
SMTP_FROM=noreply@lcms.com
SMTP_USER=
SMTP_PASS=

# JWT Secret (Change this in production!)
JWT_SECRET=your-super-secret-jwt-key-change-in-production

---

// Dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install git (required for some Go modules)
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Expose port
EXPOSE 3000

# Run the application
CMD ["./main"]

---

// docker-compose.yml (Complete version with your API)
services:
  db:
    image: postgres:bookworm
    environment:
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: lcms
    volumes: 
      - "./data/db:/var/lib/postgresql/data"
    ports: 
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  meili:
    image: getmeili/meilisearch:v1.16
    environment:
      MEILI_NO_ANALYTICS: "true"
    volumes: 
      - "./data/meili:/meili_data"
    ports: 
      - "7700:7700"

  minio:
    image: minio/minio
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minio
      MINIO_ROOT_PASSWORD: minio123
    volumes: 
      - "./data/minio:/data"
    ports: 
      - "9000:9000"
      - "9001:9001"

  mailhog:
    image: mailhog/mailhog
    ports: 
      - "1025:1025"
      - "8025:8025"

  api:
    build: .
    ports:
      - "3000:3000"
    environment:
      DB_HOST: db
      DB_PORT: 5432
      DB_USER: postgres
      DB_PASSWORD: postgres
      DB_NAME: lcms
      MINIO_ENDPOINT: minio:9000
      MINIO_ACCESS_KEY: minio
      MINIO_SECRET_KEY: minio123
      MINIO_USE_SSL: false
      MEILI_HOST: http://meili:7700
      SMTP_HOST: mailhog
      SMTP_PORT: 1025
      SMTP_FROM: noreply@lcms.com
    depends_on:
      db:
        condition: service_healthy
      meili:
        condition: service_started
      minio:
        condition: service_started
      mailhog:
        condition: service_started
    restart: unless-stopped

---

// Makefile
.PHONY: help build run test clean docker-up docker-down migrate

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build: ## Build the application
	go build -o bin/main .

run: ## Run the application
	go run .

test: ## Run tests
	go test -v ./...

clean: ## Clean build artifacts
	rm -rf bin/

docker-up: ## Start all services with Docker Compose
	docker-compose up -d

docker-down: ## Stop all services
	docker-compose down

docker-logs: ## View logs
	docker-compose logs -f api

migrate: ## Run database migrations (auto-migrate on startup)
	@echo "Migrations run automatically on startup"

dev: ## Start development environment
	docker-compose up -d db meili minio mailhog
	@echo "Waiting for services to be ready..."
	@sleep 5
	go run .

---

// README.md
# Legal Case Management System API

A comprehensive REST API built with Go and Fiber for managing legal cases, documents, and users.

## Features

- **User Management**: Multi-role authentication (Admin, Lawyer, Staff, Client)
- **Case Management**: Full CRUD operations for legal cases
- **Document Storage**: File upload/download with MinIO object storage
- **Search**: Full-text search across cases and documents using Meilisearch
- **Notifications**: Email notifications via SMTP (MailHog for development)
- **Security**: JWT-based authentication with role-based access control

## Tech Stack

- **Backend**: Go with Fiber framework
- **Database**: PostgreSQL with GORM ORM
- **Storage**: MinIO for document storage
- **Search**: Meilisearch for full-text search
- **Email**: SMTP with MailHog for development
- **Authentication**: JWT tokens

## Quick Start

### Prerequisites
- Docker and Docker Compose
- Go 1.21+ (for local development)

### Using Docker (Recommended)
```bash
# Clone the repository
git clone <your-repo-url>
cd lcms-api

# Start all services
make docker-up

# View logs
make docker-logs
```

### Local Development
```bash
# Start external services only
make dev

# This will start PostgreSQL, Meilisearch, MinIO, and MailHog
# Then run the Go API locally
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - User login
- `GET /api/v1/auth/me` - Get current user

### Users
- `GET /api/v1/users` - List users (admin only)
- `GET /api/v1/users/:id` - Get user details

### Cases
- `POST /api/v1/cases` - Create new case
- `GET /api/v1/cases` - List cases with filters
- `GET /api/v1/cases/:id` - Get case details
- `PUT /api/v1/cases/:id` - Update case
- `DELETE /api/v1/cases/:id` - Archive case

### Documents
- `POST /api/v1/cases/:id/documents` - Upload document
- `GET /api/v1/cases/:id/documents` - List case documents

### Search
- `GET /api/v1/search?q=term` - Search cases and documents

### Notifications
- `POST /api/v1/cases/:id/notify` - Send email notifications

## Default Admin User

- Email: `admin@lcms.com`
- Password: `admin123`

## Environment Variables

Copy `.env.example` to `.env` and modify as needed.

## Services Access

When running with Docker Compose:
- **API**: http://localhost:3000
- **MinIO Console**: http://localhost:9001
- **Meilisearch**: http://localhost:7700
- **MailHog**: http://localhost:8025
- **PostgreSQL**: localhost:5432

## API Usage Examples

### Register a new user
```bash
curl -X POST http://localhost:3000/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "lawyer@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "role": "lawyer"
  }'
```

### Login
```bash
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "lawyer@example.com",
    "password": "password123"
  }'
```

### Create a case
```bash
curl -X POST http://localhost:3000/api/v1/cases \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "title": "Personal Injury Case",
    "description": "Client injured in car accident",
    "priority": "high",
    "client_id": 2
  }'
```

### Upload a document
```bash
curl -X POST http://localhost:3000/api/v1/cases/1/documents \
  -H "Authorization: Bearer <your-jwt-token>" \
  -F "file=@document.pdf"
```

## Security Features

- Password hashing with bcrypt
- JWT token authentication
- Role-based access control
- Input validation and sanitization
- CORS protection
- File upload validation

## Development

### Project Structure
```
lcms-api/
├── main.go              # Main application file
├── go.mod              # Go module file
├── go.sum              # Go module checksums
├── Dockerfile          # Docker configuration
├── docker-compose.yml  # Docker Compose configuration
├── .env.example        # Environment variables example
├── Makefile            # Build and development commands
└── README.md           # This file
```

### Adding New Features

1. **Models**: Add new structs to the models section
2. **Routes**: Add new routes in the `setupRoutes` function
3. **Handlers**: Implement handler functions
4. **Middleware**: Add custom middleware as needed
5. **Search**: Update Meilisearch indexing for new searchable content

## Production Deployment

1. **Security**: Change JWT secret and all default passwords
2. **Environment**: Set production environment variables
3. **Database**: Use managed PostgreSQL service
4. **Storage**: Use cloud object storage (AWS S3, etc.)
5. **Search**: Use managed Meilisearch or Elasticsearch
6. **Email**: Configure SMTP with real email service
7. **SSL/TLS**: Enable HTTPS with reverse proxy (nginx, Cloudflare)
8. **Monitoring**: Add logging and monitoring solutions

## License

This project is licensed under the MIT License.