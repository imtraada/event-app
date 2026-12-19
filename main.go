package main

import (
	"log"
	"net/http"

	"example.com/events-app/config"
	"example.com/events-app/models"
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
		api.POST("/events", CreateEvent)
		api.GET("/events", getEvents)
	}

	server.Run(":8080")
}

// func menapilakn semua event
func getEvents(context *gin.Context) {
	events := models.GetAllEvents()

	context.JSON(http.StatusOK, events)
}

// func untuk membuat event baru
func CreateEvent(context *gin.Context) {
	var event models.Event
	err := context.ShouldBindJSON(&event)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Tidak dapat memproses request data",
			"error":   err.Error(),
		})

		return
	}

	// data dummy
	event.Userid = 1

	// save inputan
	event.Save()

	context.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan event",
		"data":    event,
	})

}
