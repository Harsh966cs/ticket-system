package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"gorm.io/gorm"
)

// App bundles shared dependencies (right now, just the DB) so handlers
// don't rely on package-level globals and can be unit tested with a
// mock/in-memory DB later if needed.
type App struct {
	db *gorm.DB
}

// POST /auth/register
func (app *App) register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "name and password are required")
		return
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to process password")
		return
	}

	user := User{Name: req.Name, Password: hash}
	if err := app.db.Create(&user).Error; err != nil {
		// Most likely cause: the unique constraint on Name was violated.
		writeError(w, http.StatusConflict, "user already exists")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

// POST /auth/login
func (app *App) login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var user User
	err := app.db.Where("name = ?", req.Name).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Deliberately vague: don't reveal whether the username exists.
			writeError(w, http.StatusUnauthorized, "invalid name or password")
			return
		}
		writeError(w, http.StatusInternalServerError, "database error")
		return
	}

	if !checkPassword(user.Password, req.Password) {
		writeError(w, http.StatusUnauthorized, "invalid name or password")
		return
	}

	token, err := generateToken(user.ID, user.Name)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	writeJSON(w, http.StatusOK, LoginResponse{Token: token})
}
