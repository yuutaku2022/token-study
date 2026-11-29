package main

import (
	"github.com/golang-jwt/jwt/v5"
	"time"
	"fmt"
)

type TokenClaims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}

var jwtSecret = []byte("my-secret-key-for-study")

func generateToken(userID int) (string, error) {
	claims := TokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err :=token.SignedString(jwtSecret)
	
	if err != nil {
		return "", err
	}
	fmt.Println(tokenString)
	return tokenString, err
}