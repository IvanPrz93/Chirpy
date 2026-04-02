package main

import (
	"net/http"
	"github.com/google/uuid"

	"github.com/IvanPrz93/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	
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

	chirpId, err := uuid.Parse(r.PathValue("chirpID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid Chirp Id: " + err.Error())
		return
    }

	chirp, err := cfg.db.GetSingleChirp(r.Context(), chirpId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Couldn't find chirp: " + err.Error())
		return
    }

	if chirp.UserID != user_id {
		respondWithError(w, http.StatusForbidden, "No Valid User: ")
		return
	}

	err = cfg.db.DeleteChirp(r.Context(), chirpId)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't delete chirp: " + err.Error())
		return
    }

	respondWithJSON(w, http.StatusNoContent, nil)
}
