package controllers

import (
	"net/http"
	"os"
	"time"

	"example.com/events-app/config"
	"example.com/events-app/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthInputRegister struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthInputLogin struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func RegisterUser(context *gin.Context) {
	var input AuthInputRegister

	// validasi input
	err := context.ShouldBindJSON(&input)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// hassing password
	hashedPassword, errHash := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if errHash != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "gagal enkripsi password",
		})
		return
	}

	// simpan database user
	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	userCreated := config.DB.Create(&user).Error

	if userCreated != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": "email mungkin sudah terdaftar",
		})
		return
	}
	context.JSON(http.StatusCreated, gin.H{
		"message": "user berhasil didaftarkan",
		// memanggil data user
		"user": gin.H{
			"id":     user.ID,
			"name":   user.Name,
			"email":  user.Email,
			"events": user.Events,
		},
	})
	return
}

func LoginUser(context *gin.Context) {
	var input AuthInputLogin

	// validasi input
	err := context.ShouldBindJSON(&input)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	var user models.User
	userData := config.DB.Where("email = ?", input.Email).First(&user).Error
	if userData != nil {
		context.JSON(http.StatusUnauthorized, gin.H{
			"error": "email tidak ditemukan",
		})
		return
	}

	// validasi password
	errPassword := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))
	if errPassword != nil {
		context.JSON(http.StatusUnauthorized, gin.H{
			"error": "password salah",
		})
		return
	}

	// buat token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(),
	})

	tokenString, errToken := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if errToken != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "gagal memuat token",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "Login berhasil",
		"token":   tokenString,
		"user": gin.H{
			"id":     user.ID,
			"name":   user.Name,
			"email":  user.Email,
			"events": user.Events,
		},
	})
}

func GetCurrentUser(context *gin.Context) {
	// ambil user id
	UserID, exists := context.Get("userID")
	if !exists {
		context.JSON(http.StatusInternalServerError, gin.H{
			"error": "tidak authentikasi",
		})
		return
	}

	var user models.User
	userData := config.DB.Select("id", "name", "email").First(&user, UserID).Error
	if userData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"error": "user tidak ditemukan",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":     user.ID,
			"name":   user.Name,
			"email":  user.Email,
			"events": user.Events,
		},
	})
}
