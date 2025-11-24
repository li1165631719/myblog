package middleware

import (
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
)

var (
	ErrMissingAuthHeader = errors.New("authorization header is missing")
	ErrInvalidToken      = errors.New("token is invalid")
	ErrExpiredToken      = errors.New("token has expired")
)

// JWTAuthMiddleware 验证 JWT 并提取 userID
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头获取 Token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": ErrMissingAuthHeader.Error()})
			return
		}

		// 2. 检查 Bearer 格式
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidToken.Error()})
			return
		}

		tokenString := parts[1]

		// 3. 解析 Token
		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			// 验证签名算法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, ErrInvalidToken
			}
			return []byte(os.Getenv("JWT_SECRET")), nil // 与登录服务使用相同的密钥
		})

		// 4. 处理错误
		if err != nil {
			// jwt-go returns *jwt.ValidationError with bitmask in Errors field
			if ve, ok := err.(*jwt.ValidationError); ok && ve.Errors&jwt.ValidationErrorExpired != 0 {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": ErrExpiredToken.Error()})
			} else {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidToken.Error()})
			}
			return
		}

		// 5. 验证 Token 有效性
		if !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": ErrInvalidToken.Error()})
			return
		}

		// 6. 提取 userID（与登录服务中 claims 的 "id" 字段一致）
		userID, ok := claims["id"].(float64) // JWT 默认将数字解析为 float64
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid user ID in token"})
			return
		}

		// 7. 将 userID 存入 Gin 上下文（转换为 uint）
		c.Set("userID", uint(userID))
		c.Next()
	}
}
