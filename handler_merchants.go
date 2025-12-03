package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Fa3zzz/finance_app/internal/database"
	"github.com/go-chi/chi/v5"
)

func (apiCfg *apiConfig) handlerListAllNomalizedMerchants(w http.ResponseWriter, r *http.Request, user database.User) {
	merchants, err := apiCfg.DB.GiveAllMerchants(r.Context())
	if err != nil {
		respondWithError(w, 400, "error in fecthing merchants")
		return
	}
	respondWithJson(w, 200, merchants)
}

func (apiCfg *apiConfig) handlerCreateMerchant(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "error in decoding json")
		return
	}
	merchant, err := apiCfg.DB.CreateMerchant(r.Context(), params.Name)
	if err != nil {
		respondWithError(w, 400, "error in merchant creation")
		return
	}
	respondWithJson(w, 200, merchant)
}

func (apiCfg *apiConfig) handlerAddAliasToMerchant(w http.ResponseWriter, r *http.Request, user database.User) {
	merId := chi.URLParam(r, "mer_id")
	merID, err := strconv.Atoi(merId)
	if err != nil {
		respondWithError(w, 400, "error, invalid URL")
		return
	}

	type Parameters struct {
		Alias string `json:"alias"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "error in decoding json")
		return
	}

	mercAlias, err := apiCfg.DB.CreateMerchantAlias(r.Context(), database.CreateMerchantAliasParams{
		MerchantID: int32(merID),
		Alias:      params.Alias,
	})
	if err != nil {
		respondWithError(w, 400, "error in alias creation")
		return
	}
	respondWithJson(w, 201, mercAlias)

}
