package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

func SimpleMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		log.Println("Start func - Check form middleware")

		ctx.Next()

		log.Println("End func - Check from middleware")
	}
}
