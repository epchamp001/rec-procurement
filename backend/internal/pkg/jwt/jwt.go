package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenService interface {
	Generate(userID int64, role string) (accessToken string, expiresInSec int64, err error)
	ParseAccessToken(tokenString string) (*Claims, error)
}

type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type TokenServiceImpl struct {
	secret    string
	expireSec int
}

func NewTokenService(accessSecret string, accessExpSec int) TokenService {
	return &TokenServiceImpl{
		secret:    accessSecret,
		expireSec: accessExpSec,
	}
}

func (s *TokenServiceImpl) Generate(userID int64, role string) (string, int64, error) {
	now := time.Now()
	exp := now.Add(time.Duration(s.expireSec) * time.Second)
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessToken, err := tok.SignedString([]byte(s.secret))
	if err != nil {
		return "", 0, fmt.Errorf("sign token: %w", err)
	}
	return accessToken, int64(s.expireSec), nil
}

func (s *TokenServiceImpl) ParseAccessToken(tokenString string) (*Claims, error) {
	tok, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secret), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := tok.Claims.(*Claims)
	if !ok || !tok.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}
