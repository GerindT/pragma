package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/pyramid-backstage/backend/internal/db"
	"github.com/pyramid-backstage/backend/internal/handlers"
	"github.com/pyramid-backstage/backend/internal/middleware"
	"github.com/pyramid-backstage/backend/internal/ws"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment")
	}

	if os.Getenv("GIN_MODE") == "release" || os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	database, err := db.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	if err := db.Seed(database); err != nil {
		log.Fatalf("Failed to seed data: %v", err)
	}

	// Init WebSocket hub
	ws.InitHub()

	r := gin.Default()

	// ── CORS middleware (only when CORS_ORIGIN is set, e.g. local dev) ──
	if corsOrigin := os.Getenv("CORS_ORIGIN"); corsOrigin != "" {
		r.Use(func(c *gin.Context) {
			c.Header("Access-Control-Allow-Origin", corsOrigin)
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")

			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}

			c.Next()
		})
	}

	// ── Request logging middleware ──
	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		log.Printf("%s %s %d %s", c.Request.Method, c.Request.URL.Path, c.Writer.Status(), duration)
	})

	// Static uploads (floor plan images) — served without auth so customers can view plans
	r.Static("/api/uploads", "./uploads")

	// Public routes (no auth)
	api := r.Group("/api")
	handlers.RegisterAuthRoutes(api, database)   // login, register, logout, me
	handlers.RegisterWSRoutes(api)               // WebSocket
	handlers.RegisterAIRoutes(api, database)     // AI chat
	handlers.RegisterPublicRoutes(api, database) // Public spaces browser

	// Protected routes (any authenticated user — customer self-service)
	protected := api.Group("")
	protected.Use(middleware.AuthRequired(database))
	{
		handlers.RegisterSpaceRoutes(protected, database)
		handlers.RegisterAssetRoutes(protected, database)
		handlers.RegisterEventAssetRoutes(protected, database)
		handlers.RegisterCustomerRoutes(protected, database)
	}

	// Staff event management (admin, event_manager, inventory_staff)
	staff := api.Group("")
	staff.Use(middleware.AuthRequired(database))
	staff.Use(middleware.RequireRole("admin", "event_manager", "inventory_staff"))
	{
		handlers.RegisterEventRoutes(staff, database)
		handlers.RegisterTaskRoutes(staff, database)
		handlers.RegisterExportRoutes(staff, database)
		handlers.RegisterFloorRoutes(staff, database)
		handlers.RegisterAvailabilityRoutes(staff, database)
		handlers.RegisterInventoryCalendarRoutes(staff, database)
	}

	// Dashboard routes (admin, event_manager, inventory_staff)
	dashboardGroup := api.Group("")
	dashboardGroup.Use(middleware.AuthRequired(database))
	dashboardGroup.Use(middleware.RequireRole("admin", "event_manager", "inventory_staff"))
	{
		handlers.RegisterDashboardRoutes(dashboardGroup, database)
	}

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
