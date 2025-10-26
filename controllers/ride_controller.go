package controllers

import (
    "time"
    "ride-sharing/config"
    "ride-sharing/middleware"
    "ride-sharing/models"

    "github.com/gofiber/fiber/v2"
)

// CreateRideInput represents the request to create a new ride
type CreateRideInput struct {
    PickupLocation  string  `json:"pickup_location"`
    PickupLat       float64 `json:"pickup_lat"`
    PickupLng       float64 `json:"pickup_lng"`
    DropoffLocation string  `json:"dropoff_location"`
    DropoffLat      float64 `json:"dropoff_lat"`
    DropoffLng      float64 `json:"dropoff_lng"`
}

// CreateRide creates a new ride request
func CreateRide(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    userRole := middleware.GetUserRole(c)

    // Only riders can create rides
    if userRole != "rider" {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "Only riders can create ride requests",
        })
    }

    var input CreateRideInput
    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }

    // Validate input
    if input.PickupLocation == "" || input.DropoffLocation == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Pickup and dropoff locations are required",
        })
    }

    // Calculate fare (simplified - you can implement a more sophisticated algorithm)
    fare := calculateFare(input.PickupLat, input.PickupLng, input.DropoffLat, input.DropoffLng)

    // Create ride
    ride := models.Ride{
        RiderID:         userID,
        PickupLocation:  input.PickupLocation,
        PickupLat:       input.PickupLat,
        PickupLng:       input.PickupLng,
        DropoffLocation: input.DropoffLocation,
        DropoffLat:      input.DropoffLat,
        DropoffLng:      input.DropoffLng,
        Fare:            fare,
        Status:          "requested",
        PaymentStatus:   "pending",
    }

    if err := config.DB.Create(&ride).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to create ride",
        })
    }

    // Preload rider information
    config.DB.Preload("Rider").First(&ride, ride.ID)

    return c.Status(fiber.StatusCreated).JSON(fiber.Map{
        "message": "Ride created successfully",
        "ride":    ride,
    })
}

// GetRides returns all rides for the authenticated user
func GetRides(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    userRole := middleware.GetUserRole(c)

    var rides []models.Ride
    query := config.DB.Preload("Rider").Preload("Driver")

    // Filter based on user role
    if userRole == "rider" {
        query = query.Where("rider_id = ?", userID)
    } else if userRole == "driver" {
        query = query.Where("driver_id = ?", userID)
    }

    // Optional status filter
    status := c.Query("status")
    if status != "" {
        query = query.Where("status = ?", status)
    }

    if err := query.Order("created_at DESC").Find(&rides).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to fetch rides",
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "rides": rides,
    })
}

// GetRide returns a specific ride by ID
func GetRide(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    rideID := c.Params("id")

    var ride models.Ride
    if err := config.DB.Preload("Rider").Preload("Driver").First(&ride, rideID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Ride not found",
        })
    }

    // Check if user has access to this ride
    if ride.RiderID != userID && (ride.DriverID == nil || *ride.DriverID != userID) {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "You don't have access to this ride",
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "ride": ride,
    })
}

// CancelRide cancels a ride
func CancelRide(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    rideID := c.Params("id")

    var ride models.Ride
    if err := config.DB.First(&ride, rideID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Ride not found",
        })
    }

    // Check if user is the rider
    if ride.RiderID != userID {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "Only the rider can cancel the ride",
        })
    }

    // Check if ride can be cancelled
    if ride.Status == "completed" || ride.Status == "cancelled" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Cannot cancel a completed or already cancelled ride",
        })
    }

    // Parse cancel reason
    var input struct {
        Reason string `json:"reason"`
    }
    c.BodyParser(&input)

    // Update ride status
    now := time.Now()
    ride.Status = "cancelled"
    ride.CancelReason = input.Reason
    ride.CancelledAt = &now

    if err := config.DB.Save(&ride).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to cancel ride",
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Ride cancelled successfully",
        "ride":    ride,
    })
}

// RateRide allows users to rate a completed ride
func RateRide(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)
    userRole := middleware.GetUserRole(c)
    rideID := c.Params("id")

    var ride models.Ride
    if err := config.DB.First(&ride, rideID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "Ride not found",
        })
    }

    // Check if ride is completed
    if ride.Status != "completed" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Can only rate completed rides",
        })
    }

    // Parse rating
    var input struct {
        Rating int `json:"rating"`
    }
    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }

    // Validate rating
    if input.Rating < 1 || input.Rating > 5 {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Rating must be between 1 and 5",
        })
    }

    // Update rating based on user role
    if userRole == "rider" && ride.RiderID == userID {
        if ride.DriverRating != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "You have already rated this ride",
            })
        }
        ride.DriverRating = &input.Rating

        // Update driver's rating
        if ride.DriverID != nil {
            updateUserRating(*ride.DriverID, input.Rating)
        }
    } else if userRole == "driver" && ride.DriverID != nil && *ride.DriverID == userID {
        if ride.RiderRating != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
                "error": "You have already rated this ride",
            })
        }
        ride.RiderRating = &input.Rating

        // Update rider's rating
        updateUserRating(ride.RiderID, input.Rating)
    } else {
        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "You don't have permission to rate this ride",
        })
    }

    if err := config.DB.Save(&ride).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to save rating",
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Rating submitted successfully",
        "ride":    ride,
    })
}

// Helper function to calculate fare (simplified)
func calculateFare(pickupLat, pickupLng, dropoffLat, dropoffLng float64) float64 {
    // Simplified fare calculation
    // In a real app, you'd use a proper distance calculation algorithm
    // and consider factors like traffic, time of day, etc.
    baseFare := 50.0  // Base fare in your currency
    perKmRate := 15.0 // Rate per kilometer

    // Simple distance calculation (not accurate, use proper geo library in production)
    distance := ((dropoffLat - pickupLat) * (dropoffLat - pickupLat)) +
        ((dropoffLng - pickupLng) * (dropoffLng - pickupLng))
    estimatedKm := distance * 111 // Rough conversion

    if estimatedKm < 0 {
        estimatedKm = -estimatedKm
    }

    return baseFare + (estimatedKm * perKmRate)
}

// Helper function to update user rating
func updateUserRating(userID uint, newRating int) {
    var user models.User
    if err := config.DB.First(&user, userID).Error; err != nil {
        return
    }

    // Calculate new average rating
    totalRatings := user.TotalRides
    if totalRatings == 0 {
        user.Rating = float64(newRating)
    } else {
        user.Rating = ((user.Rating * float64(totalRatings)) + float64(newRating)) / float64(totalRatings+1)
    }

    config.DB.Save(&user)
}
