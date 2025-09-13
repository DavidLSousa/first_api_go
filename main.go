package main

import (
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

	routes.SetupRoutes(app)

	port := os.Getenv("PORT")
	app.Run(":" + port)
}
