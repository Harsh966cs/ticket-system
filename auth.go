package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// hashPassword hashes a plaintext password with bcrypt.
// bcrypt.GenerateFromPassword returns ([]byte, error) — we convert to string
// once here so every caller works with plain strings.
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// checkPassword reports whether plaintext matches the stored bcrypt hash.
// IMPORTANT: bcrypt.CompareHashAndPassword(hashedPassword, password) —
// the hash always goes first. Your original code passed the hash of the
// incoming password instead of comparing against the DB's stored hash,
// which meant it was really comparing a value against itself.
func checkPassword(storedHash string, plaintextPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(plaintextPassword))
	return err == nil
}

// generateToken creates a signed JWT containing the user's id and name.
// We embed user_id in the claims so protected routes can identify the
// caller without hitting the DB just to know "who is this".
func generateToken(userID uint, name string) (string, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return "", errors.New("missing JWT_SECRET env var")
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"name":    name,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(jwtSecret))
}

// verifyToken parses and validates a JWT, returning the embedded user_id.
// This is used by the auth middleware on every protected request.
func verifyToken(tokenString string) (uint, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return 0, errors.New("missing JWT_SECRET env var")
	}

	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		// Make sure nobody can hand us a token signed with a different
		// algorithm (e.g. "none") and have it accepted.
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(jwtSecret), nil
	})
	if err != nil {
		return 0, err
	}
	if !token.Valid {
		return 0, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid token claims")
	}

	// JSON numbers decode as float64, so user_id needs a cast.
	idFloat, ok := claims["user_id"].(float64)
	if !ok {
		return 0, errors.New("token missing user_id")
	}

	return uint(idFloat), nil
}
