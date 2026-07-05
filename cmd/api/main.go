package main

import (
	"fmt"

	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/product"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/config"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/middleware"
	shared_entity "github.com/arttVinci/golang-modular-monolith/internal/shared/middleware/entity"
	shared_repo "github.com/arttVinci/golang-modular-monolith/internal/shared/middleware/repository"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/module"
)

// @title           Golang Modular Monolith API
// @version         1.0
// @description     API Documentation for Golang Modular Monolith template.

// @BasePath  /api

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	viperConfig := config.NewViper()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	validate := config.NewValidator(viperConfig)
	app := config.NewFiber(viperConfig)

	// Shared: revoked token migration & repository
	if err := db.AutoMigrate(&shared_entity.RevokedToken{}); err != nil {
		log.Fatalf("Failed to migrate revoked_tokens: %v", err)
	}
	revokedTokenRepo := shared_repo.NewRevokedTokenRepository(log)

	// Auth Middleware
	authMw := middleware.AuthMiddleware(viperConfig, db, revokedTokenRepo, log)

	// Module initialization (ordered by dependency)
	authModule := auth.New(db, log, validate, viperConfig, revokedTokenRepo)
	storeModule := store.New(db, log, validate, authModule.Client())
	productModule := product.New(db, log, validate, storeModule.Client())

	// Register all modules
	modules := []module.Module{
		authModule,
		storeModule,
		productModule,
	}

	// Auto-migration (each module migrates its own tables)
	for _, m := range modules {
		if err := m.Migrate(); err != nil {
			log.Fatalf("Failed to migrate: %v", err)
		}
	}

	// Route registration
	api := app.Group("/api")
	for _, m := range modules {
		m.RegisterRoutes(api, authMw)
	}

	// Start server
	port := viperConfig.GetInt("web.port")
	if port == 0 {
		port = 8080
	}

	log.Infof("Server is starting on port :%d", port)

	err := app.Listen(fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
