package routes

import (
	"auth-service/internal/config"
	"auth-service/internal/handler"
	"auth-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(
	r *gin.Engine,
	authHandler *handler.AuthHandler,
	cfg *config.Config,
) {

	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	protected := r.Group("/auth")
	protected.Use(
		middleware.JWTAuth(cfg),
	)

	{
		protected.GET("/me", authHandler.Me)
	}
}
