package routes

import (
    "ride-sharing/controllers"
    "ride-sharing/middleware"

    "github.com/gofiber/fiber/v2"
)

// SetupRideRoutes sets up all ride-related routes
func SetupRideRoutes(app *fiber.App) {
    rides := app.Group("/api/rides", middleware.JWTProtected())

    // Ride management routes
    rides.Post("/", controllers.CreateRide)           // Create a new ride
    rides.Get("/", controllers.GetRides)              // Get all rides for the user
    rides.Get("/:id", controllers.GetRide)            // Get a specific ride
    rides.Delete("/:id", controllers.CancelRide)      // Cancel a ride
    rides.Post("/:id/rate", controllers.RateRide)     // Rate a completed ride
}
