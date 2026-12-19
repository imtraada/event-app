package main

import (
	"net/http"
	"time"

	"example.com/events-app/models"
	"github.com/gin-gonic/gin"
)

func main() {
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

	tm := time.Now()

	// data dummy
	event.Id = 1
	event.Userid = 1
	event.DateTime = tm

	// save inputan
	event.Save()

	context.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan event",
		"data":    event,
	})

}
