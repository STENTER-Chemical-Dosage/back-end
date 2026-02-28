package handlers

// This package contains HTTP handlers that translate transport concerns
// (Gin requests/responses) into service calls. Keep handlers thin: validate
// input, call services, and map errors to HTTP responses.
