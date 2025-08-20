package main

import (
	"fmt"
	"log"
	"test123/internal/config"
	"test123/internal/platform/cache"
	"test123/internal/platform/database"
	"test123/internal/platform/queue"
	userHandler "test123/pkg/user/delivery/http"
	userRepository "test123/pkg/user/repository"
	userUseCase "test123/pkg/user/usecase"

	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
)

func main() {
	cfg := config.LoadConfig()

	app := fiber.New()

	// Apply rate limiting
	app.Use(limiter.New(limiter.Config{
		Max:        20,
		Expiration: 30 * time.Second,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
	}))

	// Initialize PostgreSQL
	dbClient := database.NewPostgreSQLClient(cfg.DBURL)

	// Initialize Redis
	redisClient := cache.NewRedisClient(cfg.RedisAddr)
	userCache := cache.NewRedisCache(redisClient.Client, 5*time.Minute)

	// Initialize RabbitMQ
	rmqClient := queue.NewRabbitMQClient(cfg.RabbitMQURL)
	defer rmqClient.Close()
	userPublisher, err := queue.NewUserRegisteredPublisher(rmqClient.Ch)
	if err != nil {
		log.Fatalf("Failed to create user registered publisher: %v", err)
	}

	// Initialize User components
	repo := userRepository.NewPostgresUserRepository(dbClient)
	uc := userUseCase.NewUserUseCase(repo, userCache, userPublisher)
	userHandler.NewUserHandler(app, uc)

	log.Fatal(app.Listen(fmt.Sprintf(":%s", cfg.AppPort)))
}
