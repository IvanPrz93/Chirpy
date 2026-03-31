package main

import (
	"net/http"
	
	
	"github.com/IvanPrz93/chirpy/internal/auth"

)

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized , "No header: " + err.Error())
		return
    }

	err = cfg.db.Revoke(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError , "Error: " + err.Error())
		return
    }

	respondWithJSON(w, http.StatusNoContent, nil)

}