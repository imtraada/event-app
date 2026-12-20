package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func RequiredAuth() gin.HandlerFunc {
	return func(context *gin.Context) {
		// pengambilan token
		tokenString := context.GetHeader("Authorization")
		if tokenString == "" || !strings.HasPrefix(tokenString, "Bearer ") {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "kode salah, masukan token dengan benar",
			})
			return
		}

		// cek tokennya
		tokenString = strings.TrimSpace(strings.TrimPrefix(tokenString, "Bearer"))
		token, _ := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		// buat sub nya
		claim, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "token tidak valid",
			})
			return
		}

		// Coba ambil sub (bisa float64 dari MapClaims atau string dari RegisteredClaims)
		var userID any
		switch v := claim["sub"].(type) {
		case float64:
			userID = int(v)
		case string:
			userID = v
		default:
			// Fallback kalau di LoginUser kamu pakainya "user_id"
			if uid, exists := claim["user_id"]; exists {
				userID = uid
			}
		}

		if userID == nil {
			context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "claim user tidak ditemukan di token",
			})
			return
		}

		context.Set("userID", userID)
		context.Next()

	}
}
