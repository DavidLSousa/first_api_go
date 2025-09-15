package routes

import (
	"first_api/auth"
	"first_api/cards"
	"first_api/middlewares"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Auth *auth.Controller
	// Cards *cards.Controller
}

func SetupRoutes(r *gin.Engine, handlers Handlers) {

	authRoutes := r.Group("/api/v1/auth")
	authRoutes.Use()
	{
		authRoutes.POST("/login", handlers.Auth.Login)
		authRoutes.POST("/register", handlers.Auth.Register)
		authRoutes.POST("/logout", handlers.Auth.Logout)
	}

	cardRoutes := r.Group("/api/v1/card")
	cardRoutes.Use(middlewares.AuthMiddleware())
	{
		cardRoutes.GET("/", cards.GetCards)
		cardRoutes.GET("/:id", cards.GetCardByID)
		cardRoutes.POST("/", cards.CreateCard)
		cardRoutes.PUT("/:id", cards.UpdateCard)
		cardRoutes.PUT("/", cards.UpdateManyCard)
		cardRoutes.DELETE("/:id", cards.DeleteCard)
	}
}
