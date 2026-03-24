package main

import (
	"log"

	"github.com/anuragverma57/rbac-go-fiber/internal/config"
	"github.com/anuragverma57/rbac-go-fiber/internal/database"
	"github.com/anuragverma57/rbac-go-fiber/internal/handlers"
	"github.com/anuragverma57/rbac-go-fiber/internal/middleware"
	"github.com/anuragverma57/rbac-go-fiber/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	cfg := config.Load()
	database.Connect(cfg.DSN())

	// Auto-migrate tables
	database.DB.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
	)

	app := fiber.New()
	app.Use(logger.New()) // request logging

	// Public routes — no auth needed
	auth := app.Group("/auth")
	auth.Post("/register", handlers.Register)
	auth.Post("/login", handlers.Login)

	// Protected routes — need valid JWT
	api := app.Group("/api", middleware.Protected())

	// Anyone logged in can see their profile
	api.Get("/me", handlers.GetMe)

	// Only users with "users:read" permission
	api.Get("/users", middleware.RequirePermission("users:read"), handlers.GetUsers)

	// Only users with "users:write" permission
	// api.Post("/users", middleware.RequirePermission("users:write"), handlers.CreateUser)

	// Role management — admin only
	roles := api.Group("/roles", middleware.RequirePermission("roles:manage"))
	// roles.Get("/", handlers.GetRoles)
	roles.Post("/", handlers.CreateRole)
	roles.Post("/:roleId/permissions", handlers.AssignRoleToUser)
	roles.Post("/assign", handlers.AssignRoleToUser)

	log.Fatal(app.Listen(":" + cfg.AppPort))
}
