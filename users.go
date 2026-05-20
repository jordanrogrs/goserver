package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jordanrogrs/goserver/internal/auth"
	"github.com/jordanrogrs/goserver/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type requestVals struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
	}

	decoder := json.NewDecoder(r.Body)
	req := requestVals{}
	err := decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding login: %s", err)
		respondWithError(w, http.StatusBadRequest, "Login incorrect")
		return
	}
	userLogin, err := cfg.dbQueries.GetUser(r.Context(), req.Email)
	if err != nil {
		log.Printf("Error finding user: %s", err)
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}
	match, err := auth.CheckPasswordHash(req.Password, userLogin.HashedPassword)
	if err != nil || match != true {
		log.Printf("Password error: %s", err)
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	seconds := req.ExpiresInSeconds
	if seconds <= 0 || seconds > 3600 {
		seconds = 3600
	}
	duration := time.Duration(seconds) * time.Second
	token, err := auth.MakeJWT(userLogin.ID, cfg.JWTSecret, duration)
	if err != nil {
		log.Printf("Error making token: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Couldn't log in")
		return
	}
	user := mapUser(userLogin, token)
	respondWithJSON(w, http.StatusOK, user)
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type requestVals struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	req := requestVals{}
	err := decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding user: %s", err)
		respondWithError(w, http.StatusBadRequest, "User incorrect")
		return
	}

	if req.Email == "" {
		respondWithError(w, http.StatusBadRequest, "Email is required")
		return
	}

	if req.Password == "" {
		respondWithError(w, http.StatusBadRequest, "Password is required")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error setting password")
		return
	}

	params := database.CreateUserParams{
		Email:          req.Email,
		HashedPassword: hash,
	}

	dbUser, err := cfg.dbQueries.CreateUser(r.Context(), params)
	if err != nil {
		log.Printf("Error creating user: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error creating user")
		return
	}
	user := mapUser(dbUser, "")
	respondWithJSON(w, http.StatusCreated, user)
}

func mapUser(u database.User, token string) User {
	return User{
		ID:        u.ID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		Email:     u.Email,
		Token:     token,
	}
}
