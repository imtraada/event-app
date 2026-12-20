package controllers

import (
	"errors"
	"net/http"

	"example.com/events-app/config"
	"example.com/events-app/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateEvent(context *gin.Context) {

	userID, ok := getUserIDFromContext(context)
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{
			"error": "tidak terautentikasi",
		})
	}

	var event models.Event
	err := context.ShouldBindJSON(&event)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	event.UserID = int(userID)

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
	userID, ok := getUserIDFromContext(context)
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{
			"error": "tidak terautentikasi",
		})
	}

	var event models.Event
	paramsId := context.Param("id")

	err := config.DB.First(&event, paramsId).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			context.JSON(http.StatusNotFound, gin.H{
				"error": "data event tidak ditemukan",
			})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "gagal mengambil data even",
		})
		return
	}

	// jika user id dan data event tidak 1 garis

	if event.UserID != int(userID) {
		context.JSON(http.StatusForbidden, gin.H{"error": "anda bukan pemilik event"})
		return
	}

	var input models.Event
	if err := context.ShouldBindJSON(&input); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Model(&event).Updates(input).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengupdate event"})
		return
	}
	context.JSON(http.StatusOK, gin.H{
		"message": "data berhasil diupdate",
		"event":   event,
	})

}

func DeleteEvent(context *gin.Context) {
	userID, ok := getUserIDFromContext(context)
	if !ok {
		context.JSON(http.StatusUnauthorized, gin.H{"error": "tidak terautentikasi"})
		return
	}

	var event models.Event
	paramsId := context.Param("id")

	err := config.DB.First(&event, paramsId).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			context.JSON(http.StatusNotFound, gin.H{"error": "data event tidak ditemukan"})
			return
		}
		context.JSON(http.StatusInternalServerError, gin.H{"error": "gagal mengambil data event"})
		return
	}

	if event.UserID != int(userID) {
		context.JSON(http.StatusForbidden, gin.H{"error": "anda bukan pemilik event"})
		return
	}

	if err := config.DB.Unscoped().Delete(&event).Error; err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menghapus event"})
		return
	}

	config.DB.Unscoped().Delete(&event)
	context.JSON(http.StatusOK, gin.H{
		"message": "data berhasil dihapus",
		"event":   event,
	})
}

func getUserIDFromContext(c *gin.Context) (uint, bool) {
	val, exists := c.Get("userID")
	if !exists {
		return 0, false
	}

	switch v := val.(type) {
	case uint:
		return v, true
	case int:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int64:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case float64:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	default:
		return 0, false
	}
}
