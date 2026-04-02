package main

import (
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/IvanPrz93/chirpy/internal/database"
)

func (cfg *apiConfig) handlerGetChirps(w http.ResponseWriter, r *http.Request) {
	var chirps []database.Chirp
	var err error
	user_id := r.URL.Query().Get("author_id")
	
	if user_id != "" {
		user_uuid, err := uuid.Parse(user_id)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid Id: " + err.Error())
			return
		}
		chirps, err = cfg.db.GetChirpsByAuthor(r.Context(), user_uuid)
	} else {
		chirps, err = cfg.db.GetChirps(r.Context())
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't get chirps: " + err.Error())
		return
	}

	var respBody []Chirp

	for _, chirp := range chirps {
		respBody = append(respBody, Chirp{
			ID: chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body: chirp.Body,
			UserID: chirp.UserID,
		})
	}
		
	order := r.URL.Query().Get("sort")
	if order == "desc" {
		slices.Reverse(respBody)
	}

	respondWithJSON(w, http.StatusOK, respBody)
}

func (cfg *apiConfig) handlerGetSingleChirp(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Id: " + err.Error())
		return
    }

	chirp, err := cfg.db.GetSingleChirp(r.Context(), id)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't get chirp: " + err.Error())
		return
    }

	respBody := Chirp{
			ID: chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body: chirp.Body,
			UserID: chirp.UserID,
	}

	respondWithJSON(w, http.StatusOK, respBody)
}
