package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/jordanrogrs/goserver/internal/database"
)

func handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	type chirpVals struct {
		Body string `json:"body"`
	}
	type returnVals struct {
		CleanedBody string `json:"cleaned_body"`
	}

	decoder := json.NewDecoder(r.Body)
	chirp := chirpVals{}
	err := decoder.Decode(&chirp)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	if len(chirp.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	cleanBody := cleanChirp(chirp.Body)
	resp := returnVals{
		CleanedBody: cleanBody,
	}
	respondWithJSON(w, http.StatusOK, resp)
}

func cleanChirp(body string) string {
	badWords := map[string]bool{
		"kerfuffle": true,
		"sharbert":  true,
		"fornax":    true,
	}

	oldWords := strings.Split(body, " ")
	newWords := make([]string, 0, len(oldWords))

	for _, word := range oldWords {
		if badWords[strings.ToLower(word)] {
			word = "****"
		}
		newWords = append(newWords, word)
	}
	return strings.Join(newWords, " ")
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type requestVals struct {
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	req := requestVals{}
	err := decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Email == "" {
		respondWithError(w, http.StatusBadRequest, "Email is required")
		return
	}

	dbUser, err := cfg.dbQueries.CreateUser(r.Context(), req.Email)
	if err != nil {
		log.Printf("Error creating user: %s", err)
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	user := mapUser(dbUser)
	respondWithJSON(w, http.StatusCreated, user)
}

func mapUser(u database.User) User {
	return User{
		ID:        u.ID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		Email:     u.Email,
	}
}
