package main

import (
	"net/http"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/IvanPrz93/chirpy/internal/database"
	"github.com/IvanPrz93/chirpy/internal/auth"
)

type Chirp struct {
	ID        uuid.UUID		`json:"id"`
	CreatedAt time.Time		`json:"created_at"`
	UpdatedAt time.Time		`json:"updated_at"`
	Body      string		`json:"body"`
	UserID    uuid.UUID		`json:"user_id"`
}

func (cfg *apiConfig) handlerPostChirp(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
        Body 	string 		`json:"body"`
    }

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized , "No header: " + err.Error())
		return
    }

	user_id, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Valid User: " + err.Error())
		return
    }

	decoder := json.NewDecoder(r.Body)
    params := parameters{}
    err = decoder.Decode(&params)
    if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters: " + err.Error())
		return
    }
	
	if len(params.Body) > 140 {
			respondWithError(w, http.StatusBadRequest, "Chirp is too long")
		return
	}

	cleaned_body := cleanChirp(params.Body)

	chirp, err := cfg.db.PostChirp(r.Context(), database.PostChirpParams{
			Body: cleaned_body,
			UserID: user_id,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't post chirp: " + err.Error())
		return
    }

	type response struct {
		Chirp
	}

	respBody := response {
		Chirp: Chirp{
			ID: chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body: chirp.Body,
			UserID: chirp.UserID,
		},
	}

	respondWithJSON(w, http.StatusCreated, respBody)
}


func cleanChirp(chirp string) string { 
	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}

	words := strings.Split(chirp, " ")

    for i, word := range words {
        if _, ok := badWords[strings.ToLower(word)]; ok {
			words[i] = "****"
		}
    }

	cleanChirp := strings.Join(words, " ")

    return cleanChirp
}