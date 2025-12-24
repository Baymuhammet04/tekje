package main

import (
	"context"
	"log"

	"github.com/Baymuhammet04/tekje/internal/config"
	controller "github.com/Baymuhammet04/tekje/internal/controller/http/v0"
	"github.com/Baymuhammet04/tekje/internal/repository/postgres"
	"github.com/Baymuhammet04/tekje/internal/repository/redis"
	"github.com/Baymuhammet04/tekje/internal/usecase"
	"github.com/Baymuhammet04/tekje/pkg/connection"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

// @title Shop
// @version 1.0
// @description API for shop service
// @schemas http, https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name authorization
func main() {
	app := fiber.New()

	app.Get("/swagger/*", swagger.HandlerDefault)

	group := app.Group("/api/v0")

	cfg := config.LoadConfig()

	psqlDB, err := connection.NewDBConnection(context.Background(), cfg.Postgres)
	if err != nil {
		log.Printf("failed to connection db: %v", err)
	}

	bannerRepo := postgres.NewBannerRepository(psqlDB)

	redisDB, err := connection.NewCache(context.Background(), cfg.Redis)
	if err != nil {
		log.Printf("failed to connect to redis: %v", err)
	}

	redisRepo := redis.NewBannerRepositoryRedis(redisDB)

	bannerUC := usecase.NewBannerUC(bannerRepo, redisRepo)

	bannerController := controller.NewBannerController(bannerUC)

	controller.MapRoutes(group, bannerController)
	app.Listen(":3000")
}
