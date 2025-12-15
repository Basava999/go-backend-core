package routes

import (
	"github.com/gofiber/fiber/v2"
	"github.com/user/go-backend-task/internal/handler"
	"github.com/user/go-backend-task/internal/middleware"
	"github.com/user/go-backend-task/internal/repository"
	"github.com/user/go-backend-task/internal/service"
)

func SetupRoutes(app *fiber.App, db *repository.Queries) {
	// Middleware
	middleware.Setup(app)

	// Dependency Injection
	userService := service.NewUserService(db)
	userHandler := handler.NewUserHandler(userService)

	// Routes
	app.Post("/users", userHandler.CreateUser)
	app.Get("/users/:id", userHandler.GetUser)
	app.Put("/users/:id", userHandler.UpdateUser)
	app.Delete("/users/:id", userHandler.DeleteUser)
	app.Get("/users", userHandler.ListUsers)

	// Health Check
	healthHandler := handler.NewHealthHandler(db)
	app.Get("/health", healthHandler.HealthCheck)
}
