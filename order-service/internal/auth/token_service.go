package auth

import (
	"fmt"

	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"
)

type TokenService interface {
	ValidateToken(tokenString string) (uuid.UUID, error)
}

type tokenService struct {
	secret []byte
}

func NewTokenService(secret string) TokenService {
	return &tokenService{
		secret: []byte(secret),
	}
}

func (t *tokenService) ValidateToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}
		return t.secret, nil
	})
	if err != nil {
		return uuid.Nil, err
	}
	if token == nil || !token.Valid {
		return uuid.Nil, fmt.Errorf("Invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, fmt.Errorf("Invalid token claims")
	}
	userIdValue, ok := claims["user_id"].(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("invalid user ID in token")
	}
	userID, err := uuid.Parse(userIdValue)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user ID format")
	}
	if userID == uuid.Nil {
		return uuid.Nil, fmt.Errorf("user ID is nil")
	}
	return userID, nil

}
