package routes

import (
    "ride-sharing/controllers"
    "ride-sharing/middleware"

    "github.com/gofiber/fiber/v2"
)

// SetupDriverRoutes sets up all driver-related routes
func SetupDriverRoutes(app *fiber.App) {
    driver := app.Group("/api/driver", middleware.JWTProtected(), middleware.RequireDriver())

    // Driver-specific routes
    driver.Get("/available-rides", controllers.GetAvailableRides)       // View available ride requests
    driver.Post("/rides/:id/accept", controllers.AcceptRide)            // Accept a ride request
    driver.Post("/rides/:id/start", controllers.StartRide)              // Start a ride
    driver.Post("/rides/:id/complete", controllers.CompleteRide)        // Complete a ride
    driver.Post("/toggle-availability", controllers.ToggleAvailability) // Toggle online/offline status
    driver.Get("/stats", controllers.GetDriverStats)                    // Get driver statistics
}
