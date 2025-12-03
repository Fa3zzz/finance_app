package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/Fa3zzz/finance_app/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/shopspring/decimal"
)

func (apiCfg *apiConfig) handlerAddTransactions(w http.ResponseWriter, r *http.Request, user database.User) {
	accid := chi.URLParam(r, "acc_id")
	accID, err := strconv.Atoi(accid)
	if err != nil {
		respondWithError(w, 400, "invalid URL")
		return
	}

	type Parameters struct {
		MerchantRaw    string          `json:"merchant_raw"`
		Description    string          `json:"description"`
		Amount         decimal.Decimal `json:"amount"`
		Type           string          `json:"type"`
		Category       string          `json:"category"`
		IsSubscription bool            `json:"is_subscription"`
	}

	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "error in decoding json.")
		return
	}

	descNull := sql.NullString{
		String: params.Description,
		Valid:  true,
	}

	catNull := sql.NullString{
		String: params.Category,
		Valid:  true,
	}

	subNull := sql.NullBool{
		Bool:  params.IsSubscription,
		Valid: true,
	}

	balance, err := apiCfg.DB.GetBankAccountBalance(r.Context(), database.GetBankAccountBalanceParams{
		ID:     int32(accID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, "error in fetching bank details.")
		return
	}

	if params.Type == "income" {
		balance = balance.Add(params.Amount)
	} else if params.Type == "expense" || params.Type == "transfer" {
		balance = balance.Sub(params.Amount)
	}

	err = apiCfg.DB.UpdateBankAccountBalance(r.Context(), database.UpdateBankAccountBalanceParams{
		BalanceCached: balance,
		ID:            int32(accID),
		UserID:        user.ID,
	})
	if err != nil {
		respondWithError(w, 400, err.Error())
		return
	}

	transaction, err := apiCfg.DB.AddTransaction(r.Context(), database.AddTransactionParams{
		AccountID:               int32(accID),
		UserID:                  user.ID,
		MerchantRaw:             params.MerchantRaw,
		Description:             descNull,
		Amount:                  params.Amount,
		Type:                    params.Type,
		Category:                catNull,
		IsSubscriptionCandidate: subNull,
	})
	if err != nil {
		respondWithError(w, 400, "error in adding transaction")
		return
	}

	respondWithJson(w, 201, transaction)
}

func (apiCfg *apiConfig) handlerGetAllTransactions(w http.ResponseWriter, r *http.Request, user database.User) {
	transactions, err := apiCfg.DB.GetAllUserTransactions(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in getting all transactions:%v", err.Error()))
		return
	}
	respondWithJson(w, 200, transactions)
}

func (apiCfg *apiConfig) handlerEditTransaction(w http.ResponseWriter, r *http.Request, user database.User) {
	transId := chi.URLParam(r, "t_id")
	transID, err := strconv.Atoi(transId)
	if err != nil {
		respondWithError(w, 400, "Invalid URL")
		return
	}
	type Parameters struct {
		Category    string `json:"category"`
		Description string `json:"description"`
		Merchant    string `json:"merchant"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}

	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "error in decoding json")
		return
	}

	if params.Category != "" {
		err = apiCfg.DB.UpdateTransactionCategory(r.Context(), database.UpdateTransactionCategoryParams{
			Category: sql.NullString{
				String: params.Category,
				Valid:  true,
			},
			ID:     int32(transID),
			UserID: user.ID,
		})
		if err != nil {
			respondWithError(w, 400, "transaction does not exist")
			return
		}
	}
	if params.Description != "" {
		err = apiCfg.DB.UpdateTransactionDescription(r.Context(), database.UpdateTransactionDescriptionParams{
			Description: sql.NullString{
				String: params.Description,
				Valid:  true,
			},
			ID:     int32(transID),
			UserID: user.ID,
		})
		if err != nil {
			respondWithError(w, 400, "transaction does not exist")
			return
		}
	}
	if params.Merchant != "" {
		err = apiCfg.DB.UpdateTransactionMerchant(r.Context(), database.UpdateTransactionMerchantParams{
			MerchantRaw: params.Merchant,
			ID:          int32(transID),
			UserID:      user.ID,
		})
		if err != nil {
			respondWithError(w, 400, "transaction does not exist")
			return
		}
	}

	transaction, err := apiCfg.DB.GetTransactionByID(r.Context(), database.GetTransactionByIDParams{
		ID:     int32(transID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, "transaction does not exist")
		return
	}

	respondWithJson(w, 200, transaction)
}

func (apiCfg *apiConfig) hanlderDeleteTransactions(w http.ResponseWriter, r *http.Request, user database.User) {
	transId := chi.URLParam(r, "t_id")
	transID, err := strconv.Atoi(transId)
	if err != nil {
		respondWithError(w, 400, "Invalid URL")
		return
	}

	err = apiCfg.DB.DeleteTransaction(r.Context(), database.DeleteTransactionParams{
		ID:     int32(transID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("error in deleting transaction:%v", err.Error()))
		return
	}

	type Resp struct {
		Msg string `json:"msg"`
	}

	respondWithJson(w, 202, Resp{
		Msg: "Transaction deleted successfully.",
	})
}

func (apiCfg *apiConfig) handlerResolveMerchantNormalization(w http.ResponseWriter, r *http.Request, user database.User) {
	transId := chi.URLParam(r, "trans_id")
	transID, err := strconv.Atoi(transId)
	if err != nil {
		respondWithError(w, 400, "error, invalid URL")
		return
	}
	merId := chi.URLParam(r, "mer_id")
	merID, err := strconv.Atoi(merId)
	if err != nil {
		respondWithError(w, 400, "Invalid URL")
		return
	}

	transaction, err := apiCfg.DB.GetTransactionByID(r.Context(), database.GetTransactionByIDParams{
		ID:     int32(transID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, "transaction does not exist")
		return
	}

	merchRaw, err := apiCfg.DB.GetMerchantRawByID(r.Context(), database.GetMerchantRawByIDParams{
		ID:     int32(transID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, "error in fetching merchant")
		return
	}

	_, err = apiCfg.DB.GetMerchantIDByAlias(r.Context(), merchRaw)
	if err != nil {
		respondWithError(w, 400, "merchant does not exist")
		return
	}

	err = apiCfg.DB.UpdateTransactionMerchantIDNormalized(r.Context(), database.UpdateTransactionMerchantIDNormalizedParams{
		MerchantNormalizedID: sql.NullInt32{
			Int32: int32(merID),
			Valid: true,
		},
		ID:     int32(transID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, "error in updating transaction")
		return
	}
	respondWithJson(w, 200, transaction)

}
