package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/IvanPrz93/chirpy/internal/auth"
	"github.com/IvanPrz93/chirpy/internal/database"

)


func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode parameters: " + err.Error())
		return
	}
	
	user, err := cfg.db.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find user: " + err.Error())
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't match password: " + err.Error())
		return
	}
	if match == false {
		respondWithError(w, http.StatusUnauthorized, "Invalid Email or Password")
		return
	}

	accessToken, err := auth.MakeJWT(user.ID, cfg.secret, time.Duration(3600) * time.Second)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create Token: " + err.Error())
		return
	}

	refreshToken := auth.MakeRefreshToken()
	_, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token: refreshToken,
		UserID: user.ID,
		ExpiresAt: time.Now().UTC().AddDate(0, 0, 60),
	})
	
	respBody := User{
		ID: user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email: user.Email,
		Token: accessToken,
		RefreshToken: refreshToken,
	}

	respondWithJSON(w, http.StatusOK, respBody)
}