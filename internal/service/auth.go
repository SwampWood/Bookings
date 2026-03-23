package service

import (
	"errors"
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

func (service *AuthService) ParseToken(jwtToken string) (string, string, error) {
	token, err := jwt.Parse(jwtToken, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid signing method")
		}
		return []byte(service.secret), nil
	})
	if err != nil {
		return "", "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", errors.New("invalid token claims")
	}

	userId, ok := claims["user_id"].(string)
	if !ok {
		return "", "", errors.New("invalid token claims")
	}

	role, ok := claims["role"].(string)
	if !ok {
		return "", "", errors.New("invalid token claims")
	}
	return userId, role, nil
}
