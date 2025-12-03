package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Fa3zzz/finance_app/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
)

func (apiCfg *apiConfig) handlerCreateBankAccount(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		InstitutionName string          `json:"institution_name"`
		AccountType     string          `json:"account_type"`
		DisplayName     string          `json:"display_name"`
		Currency        string          `json:"currency"`
		Balance         decimal.Decimal `json:"balance"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in decoding json:%v", err))
		return
	}

	bankAccount, err := apiCfg.DB.CreateBankAccount(r.Context(), database.CreateBankAccountParams{
		UserID:          user.ID,
		InstitutionName: params.InstitutionName,
		AccountType:     params.AccountType,
		DisplayName:     params.DisplayName,
		Currency:        params.Currency,
		BalanceCached:   params.Balance,
	})
	if err != nil {
		respondWithError(w, 400, "error in creation of bank account")
		return
	}

	type Resp struct {
		DisplayName      string `json:"display_name"`
		InstituitionName string `json:"institution_name"`
		AccountType      string `json:"account_type"`
	}

	respondWithJson(w, 201, Resp{
		DisplayName:      bankAccount.DisplayName,
		InstituitionName: bankAccount.InstitutionName,
		AccountType:      bankAccount.AccountType,
	})
}

func (apiCfg *apiConfig) handlerGetAllUserAccounts(w http.ResponseWriter, r *http.Request, user database.User) {
	bankAccounts, err := apiCfg.DB.GetAllUserBankAccounts(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "error in getting user accounts.")
		return
	}
	respondWithJson(w, 200, bankAccounts)
}

func (apiCfg *apiConfig) handlerDeleteAccount(w http.ResponseWriter, r *http.Request, user database.User) {
	accid := chi.URLParam(r, "acc_id")
	accID, err := strconv.Atoi(accid)
	if err != nil {
		respondWithError(w, 400, "invalid URL")
		return
	}

	err = apiCfg.DB.DeleteBankAccountByID(r.Context(), database.DeleteBankAccountByIDParams{
		ID:     int32(accID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, "error in account deletion")
	}
	respondWithJson(w, 204, "account successfully deleted.")
}
