package userdashboard

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
)

// GenerateRandomToken generates a cryptographically secure random token
func GenerateRandomToken(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err!= nil {
		return "", fmt.Errorf("failed to generate random token: %w", err)
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// SplitString splits a string into an array of substrings
func SplitString(s string, sep string) []string {
	return strings.Split(s, sep)
}