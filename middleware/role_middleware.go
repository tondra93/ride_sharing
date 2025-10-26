package middleware

import (
    "github.com/gofiber/fiber/v2"
)

// RequireRole is a middleware that checks if the user has the required role
func RequireRole(allowedRoles ...string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        userRole := GetUserRole(c)

        if userRole == "" {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
                "error": "User role not found in context",
            })
        }

        // Check if user's role is in the allowed roles
        for _, role := range allowedRoles {
            if userRole == role {
                return c.Next()
            }
        }

        return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
            "error": "You do not have permission to access this resource",
        })
    }
}

// RequireDriver is a convenience middleware that only allows drivers
func RequireDriver() fiber.Handler {
    return RequireRole("driver")
}

// RequireRider is a convenience middleware that only allows riders
func RequireRider() fiber.Handler {
    return RequireRole("rider")
}
