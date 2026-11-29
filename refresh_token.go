package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"crypto/sha256"
  "encoding/hex"
)

func generateRefreshToken() (string, error){
	bytes := make([]byte, 32)
	_,err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	bytes_url := base64.RawURLEncoding.EncodeToString(bytes)	

	return bytes_url, nil
}

func hashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	fmt.Println(hash)
	return hex.EncodeToString(hash[:])
}