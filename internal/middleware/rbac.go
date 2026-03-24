package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// RequirePermission returns a middleware that checks if the user has the given permission
func RequirePermission(permission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		rawPerms := c.Locals("permissions")
		if rawPerms == nil {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden"})
		}

		// JWT stores arrays as []interface{}, so we type-assert accordingly
		perms, ok := rawPerms.([]interface{})
		if !ok {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden"})
		}

		for _, p := range perms {
			if p.(string) == permission {
				return c.Next() // has permission — proceed
			}
		}

		return c.Status(403).JSON(fiber.Map{"error": "Insufficient permissions"})
	}
}
