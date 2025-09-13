package routes

import (
	"first_api/auth"
	"first_api/cards"
	"first_api/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	authRoutes := r.Group("/api/v1/auth")
	authRoutes.Use()
	{
		authRoutes.POST("/login", auth.Login)
		authRoutes.POST("/register", auth.Register)
		authRoutes.POST("/logout", auth.Logout)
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
