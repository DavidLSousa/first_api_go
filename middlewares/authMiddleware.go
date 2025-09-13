package middlewares

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// token := c.GetHeader("Authorization")
		// if token == "" {
		// 	c.JSON(401, gin.H{"error": "token não fornecido"})
		// 	c.Abort() // interrompe a execução do handler
		// 	return
		// }

		fmt.Println("\nPassed through AuthMiddleware")

		c.Next()
	}
}
