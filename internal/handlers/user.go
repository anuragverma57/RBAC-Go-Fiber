package handlers

import (
	"github.com/anuragverma57/rbac-go-fiber/internal/database"
	"github.com/anuragverma57/rbac-go-fiber/internal/models"

	"github.com/gofiber/fiber/v2"
)

func GetMe(c *fiber.Ctx) error {
	userID := c.Locals("user_id")
	var user models.User
	database.DB.Preload("Roles").First(&user, userID)
	return c.JSON(user)
}

func GetUsers(c *fiber.Ctx) error {
	var users []models.User
	database.DB.Preload("Roles").Find(&users)
	return c.JSON(users)
}

func CreateRole(c *fiber.Ctx) error {
	var role models.Role
	if err := c.BodyParser(&role); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}
	database.DB.Create(&role)
	return c.Status(201).JSON(role)
}

func AssignRoleToUser(c *fiber.Ctx) error {
	var input struct {
		UserID uint `json:"user_id"`
		RoleID uint `json:"role_id"`
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	var user models.User
	var role models.Role
	database.DB.First(&user, input.UserID)
	database.DB.First(&role, input.RoleID)

	// GORM's Association API handles the many2many join table
	database.DB.Model(&user).Association("Roles").Append(&role)
	return c.JSON(fiber.Map{"message": "Role assigned"})
}
