package routes

import (
    "ride-sharing/controllers"
    "ride-sharing/middleware"

    "github.com/gofiber/fiber/v2"
)

// SetupAuthRoutes sets up all authentication-related routes
func SetupAuthRoutes(app *fiber.App) {
    auth := app.Group("/api/auth")

    // Public routes (no authentication required)
    auth.Post("/register", controllers.Register)
    auth.Post("/login", controllers.Login)

    // Protected routes (require JWT authentication)
    auth.Get("/profile", middleware.JWTProtected(), controllers.GetProfile)
    auth.Put("/profile", middleware.JWTProtected(), controllers.UpdateProfile)
}
