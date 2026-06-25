package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"auth-service/internal/config"
	"auth-service/internal/database"
	"auth-service/internal/handler"
	"auth-service/internal/repository"
	"auth-service/internal/routes"
	"auth-service/internal/service"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("cannot load .env")
	}

	cfg := config.Load()

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if err := database.AutoMigrate(db); err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepository(db)

	authService := service.NewAuthService(
		userRepo,
		cfg,
	)

	authHandler := handler.NewAuthHandler(
		authService,
	)

	router := gin.Default()

	routes.Setup(
		router,
		authHandler,
		cfg,
	)

	log.Println("Auth Service Started")

	router.Run(":" + cfg.AppPort)
}
