package main

import (
	"log"

	"example.com/events-app/config"
	"example.com/events-app/controllers"
	"example.com/events-app/middleware"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("error loading .env file")
	}

	// connect to database
	config.ConnectDB()

	server := gin.Default()

	// route
	api := server.Group("/api")
	{
		api.POST("/events", controllers.CreateEvent)
		api.GET("/events", controllers.GetEvents)
		api.GET("/events/:id", controllers.GetEventbyId)
		api.PUT("/events/:id", controllers.UpdateEvent)
		api.DELETE("/events/:id", controllers.DeleteEvent)

		api.POST("/auth/register", controllers.RegisterUser)
		api.POST("/auth/login", controllers.LoginUser)

		protected := api.Group("/")
		protected.Use(middleware.RequiredAuth())
		{
			protected.GET("/auth/me", controllers.GetCurrentUser)
		}
	}

	server.Run(":8080")
}
