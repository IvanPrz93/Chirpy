package main

import (
	"net/http"
	"database/sql"
	"encoding/json"
	"errors"
	
	"github.com/google/uuid"
	"github.com/IvanPrz93/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerUpgrade(w http.ResponseWriter, r *http.Request) {	
	type parameters struct {
		Event string `json:"event"`
		Data struct {
			UserID uuid.UUID `json:"user_id"`
		}
	}

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized , "No header: " + err.Error())
		return
    }

	if apiKey != cfg.polkaKey {
		respondWithError(w, http.StatusUnauthorized , "Api Key doesn't match: " + err.Error())
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters: " + err.Error())
		return
	}

	if params.Event != "user.upgraded" {
		respondWithJSON(w, http.StatusNoContent, nil)
		return
	}

	err = cfg.db.Upgrade(r.Context(), params.Data.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "Couldn't find user"+ err.Error())
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Couldn't update user"+ err.Error())
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
	return
}