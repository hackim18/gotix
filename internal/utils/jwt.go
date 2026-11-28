package utils

import (
	"errors"
	"fmt"
	"github.com/hackim18/gotix/internal/entity"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

type JWTHelper struct {
	secret []byte
}

func NewJWT(v *viper.Viper) *JWTHelper {
	return &JWTHelper{
		secret: []byte(v.GetString("JWT_SECRET")),
	}
}

func (j *JWTHelper) GenerateAccessToken(id uuid.UUID, email string, role entity.UserRole) (string, int64, error) {
	exp := time.Now().Add(60 * 24 * time.Minute).Unix()
	claims := jwt.MapClaims{
		"sub":   id.String(),
		"email": email,
		"role":  role,
		"exp":   exp,
		"iat":   time.Now().Unix(),
		"aud":   "gotix-api",
		"iss":   "gotix-auth",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(j.secret)
	if err != nil {
		return "", 0, err
	}
	return tokenStr, exp, nil
}

func (j *JWTHelper) GenerateRefreshToken(id uuid.UUID) (string, int64, error) {
	exp := time.Now().Add(60 * 24 * 7 * time.Hour).Unix()
	claims := jwt.MapClaims{
		"sub": id.String(),
		"exp": exp,
		"iat": time.Now().Unix(),
		"aud": "gotix-auth",
		"iss": "gotix-auth",
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(j.secret)
	if err != nil {
		return "", 0, err
	}
	return tokenStr, exp, nil
}

func (j *JWTHelper) DecodeAccessToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid or expired token")
}

func (j *JWTHelper) DecodeRefreshToken(tokenStr string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid or expired refresh token")
}
