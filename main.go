package main

import (
	v1handler "go-rest-api-2/internal/api/v1/handler"
	"go-rest-api-2/middleware"
	"go-rest-api-2/utils"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	if err := utils.RegisterValidators(); err != nil {
		panic(err)
	}
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	router := gin.Default()
	go middleware.CleanupClients()
	router.Use(middleware.LoggerMiddleware(), middleware.ApiKeyMiddleware(), middleware.RateLimitingMiddleware())

	userHandler := v1handler.NewUserHandler()
	productHandler := v1handler.NewProductHandler()
	categoryHandler := v1handler.NewCategoryHandler()

	v1 := router.Group("/api/v1")
	{
		v1.GET("/users", userHandler.GetUsersV1)
		v1.GET("/users/:id", userHandler.GetUserByIdV1)
		v1.POST("/users", userHandler.PostUserV1)
		v1.PUT("/users/:id", userHandler.PutUserV1)
		v1.DELETE("/users/:id", userHandler.DeleteUserV1)

		v1.GET("/products", productHandler.GetProductsV1)
		v1.GET("/products/:id", productHandler.GetProductByIdV1)
		v1.POST("/products", productHandler.PostProductV1)
		v1.PUT("/products/:id", productHandler.PutProductV1)
		v1.DELETE("/products/:id", productHandler.DeleteProductV1)

		v1.POST("/categories", categoryHandler.PostCategoryV1)

		news := v1.Group("/news")
		{
			newHandlerV1 := v1handler.NewNewsHandler()
			news.GET("/", newHandlerV1.GetNewsV1)
			news.GET("/:slug", newHandlerV1.GetNewsV1)
			news.POST("/", newHandlerV1.PostNewsV1)
			news.POST("/upload-file", newHandlerV1.PostUploadFileNewsV1)
			news.POST("/upload-multiple-file", newHandlerV1.PostUploadMultipleFileNewsV1)
		}
	}

	router.StaticFS("/images", gin.Dir("./uploads", false))
	router.Run()
}
