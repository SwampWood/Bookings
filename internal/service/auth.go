package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	secret string
}

func NewAuthService(jwtSecret string) *AuthService {
	return &AuthService{secret: jwtSecret}
}

func (service *AuthService) GenerateToken(role string) (string, error) {
	userId := dummyId(role)
	claims := jwt.MapClaims{
		"user_id": userId,
		"role":    role,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(service.secret))
}

func dummyId(role string) string {
	var userId string
	switch role {
	case "admin":
		userId = "00000000-0000-0000-0000-000000000001"
	case "user":
		userId = "00000000-0000-0000-0000-000000000002"
	}

	return userId
}
