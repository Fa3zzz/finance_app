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

func (apiCfg *apiConfig) handlerCreateMonthlyBudget(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		UserID       int             `json:"user_id"`
		Category     string          `json:"category"`
		AmountLimits decimal.Decimal `json:"amount_limits"`
		Month        int             `json:"month"`
		Year         int             `json:"year"`
	}

	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "error in decoding json")
		return
	}
	budget, err := apiCfg.DB.CreateMonthlybBudget(r.Context(), database.CreateMonthlybBudgetParams{
		UserID:      user.ID,
		Category:    params.Category,
		AmountLimit: params.AmountLimits,
		Month:       int32(params.Month),
		Year:        int32(params.Year),
	})
	if err != nil {
		respondWithError(w, 400, "error in budget creation")
		return
	}
	respondWithJson(w, 201, budget)
}

func (apiCfg *apiConfig) handlerListBudgetsAndUsage(w http.ResponseWriter, r *http.Request, user database.User) {
	budParams, err := apiCfg.DB.ListUserBudgetParams(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 500, "error fetching user budgets")
		return
	}

	yearMap := make(map[string]map[string]float64)

	for i := 0; i < len(budParams); i++ {
		transaction, err := apiCfg.DB.GetTransactionTotalByTypeAndDateRange(r.Context(), database.GetTransactionTotalByTypeAndDateRangeParams{
			UserID:   user.ID,
			Category: sql.NullString{String: budParams[i].Category, Valid: true},
			Column3:  budParams[i].Month,
			Column4:  budParams[i].Year,
		})
		if err != nil {
			respondWithError(w, 400, "error in getting budget usage.")
			return
		}
		dateStr := fmt.Sprintf("%v - %v", budParams[i].Year, budParams[i].Month)
		newTrans := decimal.NewFromUint64(uint64(transaction) * 100)
		usagePer := newTrans.Div(budParams[i].AmountLimit)
		catAmountMap := make(map[string]float64)
		catAmountMap[budParams[i].Category] = usagePer.InexactFloat64()
		yearMap[dateStr] = catAmountMap
	}

	respondWithJson(w, 200, yearMap)

}

func (apiCfg *apiConfig) handlerUpdateBudgetAmount(w http.ResponseWriter, r *http.Request, user database.User) {
	type Parameters struct {
		Amount decimal.Decimal `json:"amount"`
	}
	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "error decoding json")
		return
	}
	budId := chi.URLParam(r, "bud_id")
	budID, err := strconv.Atoi(budId)
	if err != nil {
		respondWithError(w, 400, "invalid URL, budget does not exist")
		return
	}
	updBudget, err := apiCfg.DB.UpdateBudgetAmountLimit(r.Context(), database.UpdateBudgetAmountLimitParams{
		AmountLimit: params.Amount,
		ID:          int32(budID),
		UserID:      user.ID,
	})
	if err != nil {
		respondWithError(w, 400, "error in updating budget")
		return
	}

	respondWithJson(w, 200, updBudget)
}

func (apiCfg *apiConfig) handlerDeleteBudget(w http.ResponseWriter, r *http.Request, user database.User) {
	budId := chi.URLParam(r, "bud_id")
	budID, err := strconv.Atoi(budId)
	if err != nil {
		respondWithError(w, 400, "invalid URL")
		return
	}
	err = apiCfg.DB.DeleteBudgetByID(r.Context(), database.DeleteBudgetByIDParams{
		ID:     int32(budID),
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 400, "error in budget deletion")
		return
	}
	type Resp struct {
		Msg string `json:"msg"`
	}
	respondWithJson(w, 200, Resp{Msg: fmt.Sprintf("Budget with id:%v successfully deleted", budID)})
}
