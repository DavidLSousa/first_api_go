package main

import (
	"first_api/auth"
	"first_api/cards"
	"first_api/routes"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	app := gin.Default()

	err := godotenv.Load()
	if err != nil {
		panic(err)
	}

	authHandlers := buildAuthModule()
	cardsHandlers := buildCardsModule()

	allHandlers := routes.Handlers{
		Auth:  authHandlers,
		Cards: cardsHandlers,
	}

	routes.SetupRoutes(app, allHandlers)

	port := os.Getenv("PORT")
	app.Run(":" + port)
}

func buildAuthModule() *auth.Controller {
	authRepo := auth.NewRepository()
	authService := auth.NewService(authRepo)
	return auth.NewController(authService)
}

func buildCardsModule() *cards.Controller {
	cardsRepo := cards.NewRepository()
	cardsService := cards.NewService(cardsRepo)
	return cards.NewController(cardsService)
}
