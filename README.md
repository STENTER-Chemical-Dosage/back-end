# Stenter Chemical Dosage Backend

Production-ready Go backend starter with clean architecture, JWT auth,
and PostgreSQL integration. Built for scalability and service growth.

## Architecture overview

This project follows a Handler -> Service -> Repository pattern:

- Handlers: HTTP layer (Gin), validates requests and formats responses
- Services: business logic, auth, and orchestration
- Repositories: data persistence and queries (GORM)

Dependencies are injected from the router setup so each layer stays
testable and replaceable.

## Folder structure

```
/cmd/server
/internal/
		/config
		/database
		/models
		/repositories
		/services
		/handlers
		/middleware
		/routes
/pkg/logger
```

## Environment variables

Create a .env file in the project root.

```
DATABASE_URL=postgresql://postgres:[YOUR-PASSWORD]@db.svetohbyasqzinlzvvky.supabase.co:5432/postgres
JWT_SECRET=your_secret_here
PORT=8080
```

An example is provided in .env.example.

## Install dependencies

```
go mod tidy
```

## Run the project

```
go run cmd/server/main.go
```

## Build

```
go build -o app cmd/server/main.go
```

## Health check

```
curl http://localhost:8080/health
```

## Authentication examples

Register

```
curl -X POST http://localhost:8080/auth/register \
	-H "Content-Type: application/json" \
	-d '{"name":"Ada","email":"ada@example.com","password":"passw0rd!"}'
```

Login

```
curl -X POST http://localhost:8080/auth/login \
	-H "Content-Type: application/json" \
	-d '{"email":"ada@example.com","password":"passw0rd!"}'
```

Access protected route

```
curl http://localhost:8080/users/me \
	-H "Authorization: Bearer <TOKEN>"
```

## Adding a new service (example: Product)

1) Create a model in /internal/models (Product struct)
2) Add a repository in /internal/repositories
3) Implement business logic in /internal/services
4) Create handlers in /internal/handlers
5) Register routes in /internal/routes/router.go
6) Protect routes with middleware (AuthMiddleware/RoleMiddleware)

## Scaling guidance

- Add new modules as new service/repository/handler sets.
- Keep DTOs and request validation in handlers.
- Move complex cross-module workflows into services.
- Extend JWT claims in internal/services/jwt.go to include new fields.
- Add migrations by updating models and re-running the app.