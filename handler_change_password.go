package main

import (
	"net/http"
	"encoding/json"

	"github.com/IvanPrz93/chirpy/internal/auth"
	"github.com/IvanPrz93/chirpy/internal/database"
)

func (cfg *apiConfig) handlerChangePassword(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password`
        Email string `json:"email"`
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

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't hash password: " + err.Error())
		return
    }

	user, err := cfg.db.ChangePassword(r.Context(), database.ChangePasswordParams{
		ID: user_id,
		Email: params.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create user: " + err.Error())
		return
    }

	respBody := User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
		IsChirpyRed: user.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusOK, respBody)
}
