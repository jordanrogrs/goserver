package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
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
		respondWithError(w, 400, err.Error())
		return
	}

	if len(chirp.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	cleanBody := cleanChirp(chirp.Body)
	resp := returnVals{
		CleanedBody: cleanBody,
	}
	respondWithJSON(w, 200, resp)
	return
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
