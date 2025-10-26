package controllers

import (
    "ride-sharing/config"
    "ride-sharing/middleware"
    "ride-sharing/models"

    "github.com/gofiber/fiber/v2"
)

// RegisterInput represents the registration request body
type RegisterInput struct {
    Name     string `json:"name"`
    Email    string `json:"email"`
    Password string `json:"password"`
    Phone    string `json:"phone"`
    Role     string `json:"role"` // "rider" or "driver"
}

// LoginInput represents the login request body
type LoginInput struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

// Register handles user registration
func Register(c *fiber.Ctx) error {
    var input RegisterInput

    // Parse request body
    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }

    // Validate input
    if input.Name == "" || input.Email == "" || input.Password == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Name, email, and password are required",
        })
    }

    // Validate role
    if input.Role != "rider" && input.Role != "driver" {
        input.Role = "rider" // Default to rider if not specified or invalid
    }

    // Check if user already exists
    var existingUser models.User
    if err := config.DB.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
        return c.Status(fiber.StatusConflict).JSON(fiber.Map{
            "error": "User with this email already exists",
        })
    }

    // Create new user
    user := models.User{
        Name:  input.Name,
        Email: input.Email,
        Phone: input.Phone,
        Role:  input.Role,
    }

    // Hash password
    if err := user.HashPassword(input.Password); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to hash password",
        })
    }

    // Save user to database
    if err := config.DB.Create(&user).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to create user",
        })
    }

    // Generate JWT token
    token, err := middleware.GenerateToken(user.ID, user.Email, user.Role)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to generate token",
        })
    }

    return c.Status(fiber.StatusCreated).JSON(fiber.Map{
        "message": "User registered successfully",
        "user": fiber.Map{
            "id":    user.ID,
            "name":  user.Name,
            "email": user.Email,
            "phone": user.Phone,
            "role":  user.Role,
        },
        "token": token,
    })
}

// Login handles user authentication
func Login(c *fiber.Ctx) error {
    var input LoginInput

    // Parse request body
    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }

    // Validate input
    if input.Email == "" || input.Password == "" {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Email and password are required",
        })
    }

    // Find user by email
    var user models.User
    if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "error": "Invalid credentials",
        })
    }

    // Check password
    if err := user.CheckPassword(input.Password); err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
            "error": "Invalid credentials",
        })
    }

    // Generate JWT token
    token, err := middleware.GenerateToken(user.ID, user.Email, user.Role)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to generate token",
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Login successful",
        "user": fiber.Map{
            "id":           user.ID,
            "name":         user.Name,
            "email":        user.Email,
            "phone":        user.Phone,
            "role":         user.Role,
            "rating":       user.Rating,
            "total_rides":  user.TotalRides,
            "is_available": user.IsAvailable,
        },
        "token": token,
    })
}

// GetProfile returns the authenticated user's profile
func GetProfile(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)

    var user models.User
    if err := config.DB.First(&user, userID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "User not found",
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "user": fiber.Map{
            "id":           user.ID,
            "name":         user.Name,
            "email":        user.Email,
            "phone":        user.Phone,
            "role":         user.Role,
            "rating":       user.Rating,
            "total_rides":  user.TotalRides,
            "is_available": user.IsAvailable,
            "created_at":   user.CreatedAt,
        },
    })
}

// UpdateProfile updates the authenticated user's profile
func UpdateProfile(c *fiber.Ctx) error {
    userID := middleware.GetUserID(c)

    var user models.User
    if err := config.DB.First(&user, userID).Error; err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
            "error": "User not found",
        })
    }

    // Parse request body
    var input struct {
        Name  string `json:"name"`
        Phone string `json:"phone"`
    }

    if err := c.BodyParser(&input); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }

    // Update user fields
    if input.Name != "" {
        user.Name = input.Name
    }
    if input.Phone != "" {
        user.Phone = input.Phone
    }

    // Save to database
    if err := config.DB.Save(&user).Error; err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
            "error": "Failed to update profile",
        })
    }

    return c.Status(fiber.StatusOK).JSON(fiber.Map{
        "message": "Profile updated successfully",
        "user": fiber.Map{
            "id":           user.ID,
            "name":         user.Name,
            "email":        user.Email,
            "phone":        user.Phone,
            "role":         user.Role,
            "rating":       user.Rating,
            "total_rides":  user.TotalRides,
            "is_available": user.IsAvailable,
        },
    })
}
