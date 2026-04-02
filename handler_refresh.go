package main

import (
	"net/http"
	"time"
	
	
	"github.com/IvanPrz93/chirpy/internal/auth"

)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized , "No header: " + err.Error())
		return
    }

	user_id, err := cfg.db.GetUserFromRefreshToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized , "No Valid Token found: " + err.Error())
		return
    }

	accessToken, err := auth.MakeJWT(user_id, cfg.secret, time.Duration(3600) * time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create Token: " + err.Error())
		return
	}

	type response struct {
		Token string `json:"token"`
	}

	respBody := response{
		Token: accessToken,
	}

	respondWithJSON(w, http.StatusOK, respBody)
}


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