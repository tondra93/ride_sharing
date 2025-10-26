package controllers

import (
    "time"
    "ride-sharing/config"
    "ride-sharing/middleware"
    "ride-sharing/models"

    "github.com/gofiber/fiber/v2"
)

// GetAvailableRides returns all requested rides that need a driver
func GetAvailableRides(c *fiber.Ctx) error {
    userRole := middleware.GetUserRole(c)

    // Only drivers can view available rides
    if userRole != "driver" {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "Only drivers can view available rides",
        })
    }

    var rides []models.Ride
    if err := config.DB.
        Preload("Rider").
        Where("status = ?", "requested").
        Where("driver_id IS NULL").
        Order("created_at DESC").
        Find(&rides).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to fetch available rides",
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "rides": rides,
    })
}

// AcceptRide allows a driver to accept a ride request
func AcceptRide(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    userRole := middleware.GetUserRole(c)
    rideID := c.Params("id")

    // Only drivers can accept rides
    if userRole != "driver" {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "Only drivers can accept rides",
        })
    }

    // Check if driver is available
    var driver models.User
    if err := config.DB.First(&driver, userID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Driver not found",
        })
    }

    if !driver.IsAvailable {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "You must be available to accept rides. Update your availability status first.",
        })
    }

    // Find the ride
    var ride models.Ride
    if err := config.DB.First(&ride, rideID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Ride not found",
        })
    }

    // Check if ride is still available
    if ride.Status != "requested" || ride.DriverID != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "This ride is no longer available",
        })
    }

    // Assign driver to ride
    now := time.Now()
    ride.DriverID = &userID
    ride.Status = "accepted"
    ride.AcceptedAt = &now

    if err := config.DB.Save(&ride).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to accept ride",
        })
    }

    // Mark driver as unavailable
    driver.IsAvailable = false
    config.DB.Save(&driver)

    // Preload rider and driver info
    config.DB.Preload("Rider").Preload("Driver").First(&ride, ride.ID)

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Ride accepted successfully",
        "ride":    ride,
    })
}

// StartRide marks a ride as started
func StartRide(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    userRole := middleware.GetUserRole(c)
    rideID := c.Params("id")

    // Only drivers can start rides
    if userRole != "driver" {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "Only drivers can start rides",
        })
    }

    var ride models.Ride
    if err := config.DB.First(&ride, rideID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Ride not found",
        })
    }

    // Check if this driver is assigned to the ride
    if ride.DriverID == nil || *ride.DriverID != userID {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "You are not assigned to this ride",
        })
    }

    // Check if ride status is accepted
    if ride.Status != "accepted" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Ride must be in accepted status to start",
        })
    }

    // Update ride status
    now := time.Now()
    ride.Status = "started"
    ride.StartedAt = &now

    if err := config.DB.Save(&ride).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to start ride",
        })
    }

    config.DB.Preload("Rider").Preload("Driver").First(&ride, ride.ID)

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Ride started successfully",
        "ride":    ride,
    })
}

// CompleteRide marks a ride as completed
func CompleteRide(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    userRole := middleware.GetUserRole(c)
    rideID := c.Params("id")

    // Only drivers can complete rides
    if userRole != "driver" {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "Only drivers can complete rides",
        })
    }

    var ride models.Ride
    if err := config.DB.First(&ride, rideID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Ride not found",
        })
    }

    // Check if this driver is assigned to the ride
    if ride.DriverID == nil || *ride.DriverID != userID {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "You are not assigned to this ride",
        })
    }

    // Check if ride is started
    if ride.Status != "started" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Ride must be in started status to complete",
        })
    }

    // Update ride status
    now := time.Now()
    ride.Status = "completed"
    ride.CompletedAt = &now
    ride.PaymentStatus = "paid" // In a real app, integrate with payment gateway

    if err := config.DB.Save(&ride).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to complete ride",
        })
    }

    // Update rider and driver total rides
    var rider models.User
    if err := config.DB.First(&rider, ride.RiderID).Error; err == nil {
        rider.TotalRides++
        config.DB.Save(&rider)
    }

    var driver models.User
    if err := config.DB.First(&driver, userID).Error; err == nil {
        driver.TotalRides++
        driver.IsAvailable = true // Make driver available again
        config.DB.Save(&driver)
    }

    config.DB.Preload("Rider").Preload("Driver").First(&ride, ride.ID)

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Ride completed successfully",
        "ride":    ride,
    })
}

// ToggleAvailability toggles the driver's availability status
func ToggleAvailability(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    userRole := middleware.GetUserRole(c)

    // Only drivers can toggle availability
    if userRole != "driver" {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "Only drivers can toggle availability",
        })
    }

    var driver models.User
    if err := config.DB.First(&driver, userID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Driver not found",
        })
    }

    // Toggle availability
    driver.IsAvailable = !driver.IsAvailable

    if err := config.DB.Save(&driver).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to update availability",
        })
    }

    status := "offline"
    if driver.IsAvailable {
        status = "online"
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message":      "Availability updated successfully",
        "is_available": driver.IsAvailable,
        "status":       status,
    })
}

// GetDriverStats returns statistics for the driver
func GetDriverStats(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    userRole := middleware.GetUserRole(c)

    // Only drivers can view driver stats
    if userRole != "driver" {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "Only drivers can view driver statistics",
        })
    }

    var driver models.User
    if err := config.DB.First(&driver, userID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Driver not found",
        })
    }

    // Get completed rides count
    var completedRides int64
    config.DB.Model(&models.Ride{}).Where("driver_id = ? AND status = ?", userID, "completed").Count(&completedRides)

    // Get total earnings (sum of fares from completed rides)
    var totalEarnings float64
    config.DB.Model(&models.Ride{}).
        Where("driver_id = ? AND status = ?", userID, "completed").
        Select("COALESCE(SUM(fare), 0)").
        Scan(&totalEarnings)

    // Get current active ride
    var activeRide *models.Ride
    config.DB.Preload("Rider").
        Where("driver_id = ? AND status IN ?", userID, []string{"accepted", "started"}).
        First(&activeRide)

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "driver": fiber.Map{
            "id":           driver.ID,
            "name":         driver.Name,
            "email":        driver.Email,
            "phone":        driver.Phone,
            "rating":       driver.Rating,
            "is_available": driver.IsAvailable,
        },
        "stats": fiber.Map{
            "total_rides":     driver.TotalRides,
            "completed_rides": completedRides,
            "total_earnings":  totalEarnings,
            "average_rating":  driver.Rating,
        },
        "active_ride": activeRide,
    })
}
