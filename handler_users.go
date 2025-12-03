package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Fa3zzz/finance_app/internal/database"
)

func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type Parameters struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in decoding json:%v", err))
		return
	}

	hashPass, err := hashPassword(params.Password)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in password hashing:%v", err))
		return
	}

	user, err := apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		Username:     params.Username,
		Email:        params.Email,
		PasswordHash: hashPass,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in user creation:%v", err))
		return
	}

	type Resp struct {
		Username string
		Msg      string
	}

	respondWithJson(w, 201, Resp{
		Username: user.Username,
		Msg:      fmt.Sprintf("account created successfully for %v, please login again", user.Username),
	})
}

func (apiCfg *apiConfig) handlerUserLogin(w http.ResponseWriter, r *http.Request) {
	type Parameters struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	params := Parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in decoding json:%v", err))
		return
	}

	dbUser, err := apiCfg.DB.GetUserByUsername(r.Context(), params.Username)
	if err != nil {
		respondWithError(w, 404, fmt.Sprintf("invalid username or password:%v", err))
		return
	}

	correctPass := checkPasswords(dbUser.PasswordHash, params.Password)

	if !correctPass {
		respondWithError(w, 401, "couldn't login, incorrect username or password")
		return
	}

	user, err := apiCfg.DB.UserLogin(r.Context(), params.Username)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in user login:%v", err))
		return
	}

	type Resp struct {
		ApiKey string `json:"api_key"`
	}

	respondWithJson(w, 200, Resp{
		ApiKey: user.ApiKey.String,
	})

}

func (apiCfg *apiConfig) hanlderReturnAuthenticatedUser(w http.ResponseWriter, r *http.Request, user database.User) {
	type Resp struct {
		Username string
		ApiKey   string
	}
	respondWithJson(w, 200, Resp{
		Username: user.Username,
		ApiKey:   user.ApiKey.String,
	})
}
