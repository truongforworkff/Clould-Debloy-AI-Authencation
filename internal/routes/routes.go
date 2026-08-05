package routes

import (
	"auth-service/internal/config"
	"auth-service/internal/handler"
	"auth-service/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Setup builds the router. It owns engine construction so the middleware
// stack cannot be bypassed by a caller assembling its own gin.Engine.
func Setup(
	authHandler *handler.AuthHandler,
	healthHandler *handler.HealthHandler,
	cfg *config.Config,
) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())
	if !cfg.IsProduction() {
		r.Use(gin.Logger())
	}

	// Probes stay outside /auth so they are never behind authentication.
	r.GET("/healthz", healthHandler.Live)
	r.GET("/readyz", healthHandler.Ready)

	// Public: reachable without an access token. /refresh belongs here because
	// callers arrive at it exactly when their access token has expired.
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
	}

	protected := r.Group("/auth")
	protected.Use(middleware.JWTAuth(cfg))
	{
		protected.GET("/me", authHandler.Me)
		protected.PATCH("/me", authHandler.UpdateMe)

		protected.POST("/change-password", authHandler.ChangePassword)

		protected.POST("/logout", authHandler.Logout)
		protected.POST("/logout-all", authHandler.LogoutAll)
	}

	return r
}
