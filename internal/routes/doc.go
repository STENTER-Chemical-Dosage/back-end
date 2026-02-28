package routes

// Module creation guide (example: Product)
// 1) Add model: internal/models/product.go
// 2) Add repository: internal/repositories/product_repository.go
// 3) Add service: internal/services/product_service.go
// 4) Add handler: internal/handlers/product_handler.go
// 5) Register routes in router.go
// 6) Protect routes using AuthMiddleware and RoleMiddleware
//
// Dependency injection flow:
// router.go builds repositories -> services -> handlers and wires them
// into Gin routes. This keeps each layer isolated and testable.
//
// Scaling tips:
// - Keep handlers thin and move logic into services.
// - Add new claims in services/jwt.go when expanding auth data.
// - Auto-migration runs in database.Connect; update models to evolve schema.
