package handlers

import (
	"shshs/utils"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("your_secret_key_change_in_production")

type Claims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// 模拟用户数据库，实际项目中应该从数据库获取
var users = map[string]string{
	"admin":  "admin123",
	"user":   "user123",
	"test":   "test123",
}

func Login(c *gin.Context) {
	var req LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, 400, "参数错误：用户名和密码不能为空")
		return
	}

	// 验证用户
	password, exists := users[req.Username]
	if !exists || password != req.Password {
		utils.Error(c, 401, "用户名或密码错误")
		return
	}

	// 生成 JWT 令牌
	token, err := generateToken(req.Username)
	if err != nil {
		utils.Error(c, 500, "生成令牌失败")
		return
	}

	utils.Success(c, gin.H{
		"token":     token,
		"username":  req.Username,
		"expires_in": 7200, // 2 小时过期
	})
}

func generateToken(username string) (string, error) {
	claims := Claims{
		UserID:   1,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "shshs-api",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtKey)
}
