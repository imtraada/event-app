package controllers

import (
	"net/http"

	"example.com/events-app/config"
	"example.com/events-app/models"
	"github.com/gin-gonic/gin"
)

func CreateEvent(context *gin.Context) {
	var event models.Event
	err := context.ShouldBindJSON(&event)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	event.Userid = 1

	config.DB.Create(&event)
	context.JSON(http.StatusCreated, gin.H{
		"message": "data berhasil dibuat",
		"event":   event,
	})
	return
}

func GetEvents(context *gin.Context) {
	var events []models.Event
	config.DB.Find(&events)
	context.JSON(http.StatusOK, gin.H{
		"message": "data berhasil ditampilkan",
		"events":  events,
	})
	return
}

func GetEventbyId(context *gin.Context) {
	var event models.Event

	paramId := context.Param("id")

	var eventData = config.DB.First(&event, paramId).Error
	if eventData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "event tidak ditemukan",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "data detail event berhasil ditampilkan",
		"event":   event,
	})

}

func UpdateEvent(context *gin.Context) {
	var event models.Event
	paramsId := context.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error
	if eventData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "data event tidak ditemukan",
		})
		return
	}

	var input models.Event
	err := context.ShouldBindJSON(&input)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	config.DB.Model(&event).Updates(input)
	context.JSON(http.StatusOK, gin.H{
		"message": "data berhasil diupdate",
		"event":   event,
	})

}

func DeleteEvent(context *gin.Context) {
	var event models.Event
	paramsId := context.Param("id")

	var eventData = config.DB.First(&event, paramsId).Error
	if eventData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "data event tidak ditemukan",
		})
		return
	}

	config.DB.Unscoped().Delete(&event)
	context.JSON(http.StatusOK, gin.H{
		"message": "data berhasil dihapus",
		"event":   event,
	})
}
