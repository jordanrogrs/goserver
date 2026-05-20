package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/google/uuid"
	"github.com/jordanrogrs/goserver/internal/auth"
	"github.com/jordanrogrs/goserver/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type requestVals struct {
		Email    string `json:"email"`
		Password string `json:"password"`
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

	token, err := auth.MakeJWT(userLogin.ID, cfg.jwtSecret)
	if err != nil {
		log.Printf("Error making token: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error loggin in")
		return
	}

	refreshToken := auth.MakeRefreshToken()

	dbRefreshToken, err := cfg.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:  refreshToken,
		UserID: userLogin.ID,
	})
	if err != nil {
		log.Printf("Error making refresh token: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error logging in")
		return
	}

	user := mapUser(userLogin, token, dbRefreshToken.Token)
	respondWithJSON(w, http.StatusOK, user)
}

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting refresh token: %s", err)
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}
	dbRefreshToken, err := cfg.dbQueries.GetRefreshToken(r.Context(), refreshToken)
	if err != nil {
		log.Printf("Error getting refresh token: %s", err)
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	token, err := auth.MakeJWT(dbRefreshToken.UserID, cfg.jwtSecret)
	if err != nil {
		log.Printf("Error getting token: %s", err)
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting refresh token: %s", err)
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}
	err = cfg.dbQueries.RevokeRefreshToken(r.Context(), refreshToken)
	if err != nil {
		log.Printf("Error revoking refresh token: %s", err)
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return
	}
	w.WriteHeader(http.StatusNoContent)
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
	user := mapUser(dbUser, "", "")
	respondWithJSON(w, http.StatusCreated, user)
}

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		log.Printf("Error getting token: %s", err)
		respondWithError(w, http.StatusUnauthorized, "User not authorized")
		return
	}
	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		log.Printf("Error validating token: %s", err)
		respondWithError(w, http.StatusUnauthorized, "User not authorized")
		return
	}

	type requestVals struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	req := requestVals{}
	err = decoder.Decode(&req)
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

	params := database.UpdateUserParams{
		Email:          req.Email,
		HashedPassword: hash,
		ID:             userID,
	}

	dbUser, err := cfg.dbQueries.UpdateUser(r.Context(), params)
	if err != nil {
		log.Printf("Error updating user: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error updating user")
		return
	}
	user := mapUser(dbUser, "", "")
	respondWithJSON(w, http.StatusOK, user)
}

func (cfg *apiConfig) handlerUpgradeChirpyRed(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		log.Printf("Error getting ApiKey: %s", err)
		respondWithError(w, http.StatusUnauthorized, "Client not authorized")
		return
	}

	if apiKey != cfg.apiKey {
		log.Printf("Incorrect ApiKey")
		respondWithError(w, http.StatusUnauthorized, "Incorrect ApiKey")
		return
	}

	type requestVals struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	req := requestVals{}
	err = decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding webhook: %s", err)
		respondWithError(w, http.StatusBadRequest, "Bad request")
		return
	}

	if req.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	err = cfg.dbQueries.UpgradeChirpyRed(r.Context(), req.Data.UserID)
	if err != nil {
		log.Printf("Error upgrading user: %s", err)
		respondWithError(w, http.StatusNotFound, "User not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func mapUser(u database.User, token, refreshToken string) User {
	return User{
		ID:           u.ID,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
		Email:        u.Email,
		IsChirpyRed:  u.IsChirpyRed,
		Token:        token,
		RefreshToken: refreshToken,
	}
}
