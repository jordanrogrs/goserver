package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jordanrogrs/goserver/internal/auth"
	"github.com/jordanrogrs/goserver/internal/database"
)

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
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
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(r.Body)
	req := requestVals{}
	err = decoder.Decode(&req)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	if len(req.Body) > 140 {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	if req.Body == "" {
		respondWithError(w, http.StatusBadRequest, "Chirp must contain characters")
		return
	}

	params := database.CreateChirpParams{
		Body:   cleanChirp(req.Body),
		UserID: userID,
	}

	dbChirp, err := cfg.dbQueries.CreateChirp(r.Context(), params)
	if err != nil {
		log.Printf("Error creating chirp: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error creating chirp")
		return
	}
	chirp := mapChirp(dbChirp)
	respondWithJSON(w, http.StatusCreated, chirp)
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

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	authorID, err := getAuthorID(r)
	if err != nil {
		log.Printf("Author ID error: %s", err)
		respondWithError(w, http.StatusBadRequest, "Author ID error")
		return
	}

	var dbChirps []database.Chirp

	if authorID != uuid.Nil {
		dbChirps, err = cfg.dbQueries.GetChirpsByAuthor(r.Context(), authorID)
	} else {
		dbChirps, err = cfg.dbQueries.GetChirps(r.Context())
	}
	if err != nil {
		log.Printf("Error getting chirps: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error getting chirps")
		return
	}

	chirps := []Chirp{}
	for _, dbChirp := range dbChirps {
		chirps = append(chirps, mapChirp(dbChirp))
	}

	sortOrder := getSortOrder(r)
	if sortOrder == "desc" {
		sort.Slice(chirps, func(i, j int) bool {
			return chirps[i].CreatedAt.After(chirps[j].CreatedAt)
		})
	}

	respondWithJSON(w, http.StatusOK, chirps)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	uid, err := uuid.Parse(id)
	if err != nil {
		log.Printf("Chirp ID incorrect: %s", err)
		respondWithError(w, http.StatusBadRequest, "Chirp ID incorrect")
		return
	}
	dbChirp, err := cfg.dbQueries.GetChirp(r.Context(), uid)
	if err != nil {
		log.Printf("Error getting chirp: %s", err)
		respondWithError(w, http.StatusNotFound, "Chirp not found")
		return
	}
	chirp := mapChirp(dbChirp)
	respondWithJSON(w, http.StatusOK, chirp)
}

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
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

	id := r.PathValue("id")
	chirpID, err := uuid.Parse(id)
	if err != nil {
		log.Printf("Chirp ID incorrect: %s", err)
		respondWithError(w, http.StatusBadRequest, "Chirp ID incorrect")
		return
	}
	dbChirp, err := cfg.dbQueries.GetChirp(r.Context(), chirpID)
	if err != nil {
		log.Printf("Error getting chirp: %s", err)
		respondWithError(w, http.StatusNotFound, "Chirp not found")
		return
	}

	if dbChirp.UserID != userID {
		log.Printf("User not authorized to delete chirp")
		respondWithError(w, http.StatusForbidden, "User not authorized to delete chirp")
		return
	}

	err = cfg.dbQueries.DeleteChirp(r.Context(), chirpID)
	if err != nil {
		log.Printf("Error deleting chirp: %s", err)
		respondWithError(w, http.StatusInternalServerError, "Error deleting chirp")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func mapChirp(c database.Chirp) Chirp {
	return Chirp{
		ID:        c.ID,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		Body:      c.Body,
		UserID:    c.UserID,
	}
}

func getAuthorID(r *http.Request) (uuid.UUID, error) {
	author := r.URL.Query().Get("author_id")
	if author == "" {
		return uuid.Nil, nil
	}
	return uuid.Parse(author)
}

func getSortOrder(r *http.Request) string {
	sort := r.URL.Query().Get("sort")
	if sort == "desc" {
		return sort
	}
	return "asc"
}
