package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Fa3zzz/finance_app/internal/database"
	"github.com/go-chi/chi/v5"
)

func (apiCfg *apiConfig) handlerCancelSubscription(w http.ResponseWriter, r *http.Request, user database.User) {
	subId := chi.URLParam(r, "sub_id")
	subID, err := strconv.Atoi(subId)
	if err != nil {
		respondWithError(w, 400, "error, invalid URL : subscription does not exist")
		return
	}
	sub, err := apiCfg.DB.CancelSubscription(r.Context(), int32(subID))
	if err != nil {
		respondWithError(w, 400, "error in subscription deletion")
		return
	}
	respondWithJson(w, 200, sub)
}

func (apiCfg *apiConfig) handlerGetAllSubscriptions(w http.ResponseWriter, r *http.Request, user database.User) {
	merchIDs, err := apiCfg.DB.GetAllMerchantIDsFromTransactions(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "user does not have any transactions")
		return
	}
	repeatingMerchIDs := make(map[int32]int32)

	for i := 0; i < len(merchIDs); i++ {
		id := merchIDs[i].Int32
		repeatingMerchIDs[id] = repeatingMerchIDs[id] + 1
	}

	validMerchIds := make([]int32, 0)
	for k, v := range repeatingMerchIDs {
		if v > 1 {
			validMerchIds = append(validMerchIds, k)
		}
	}

	for i := 0; i < len(validMerchIds); i++ {
		data, err := apiCfg.DB.GetDateAndAmountByMerchantID(r.Context(), database.GetDateAndAmountByMerchantIDParams{
			UserID: user.ID,
			MerchantNormalizedID: sql.NullInt32{
				Int32: validMerchIds[i],
				Valid: true,
			},
		})
		if err != nil {
			respondWithError(w, 400, "transaction retreival error")
			return
		}

		prevDate := data[0].Date
		prevAmount := data[0].Amount
		isSub := true
		var diff time.Duration
		var days float64

		if len(data) < 2 {
			continue
		}

		for j := 1; j < len(data); j++ {
			if !data[j].Amount.Equal(prevAmount) {
				isSub = false
				break
			}

			if j == 1 {
				diff = data[j].Date.Sub(prevDate)
				days = diff.Hours() / 24
			} else if days <= 10 {
				diff = data[j].Date.Sub(prevDate)
				days = diff.Hours() / 24
				if days > 10 {
					isSub = false
					break
				}
			} else if days <= 33 {
				diff = data[j].Date.Sub(prevDate)
				days = diff.Hours() / 24
				if days > 33 {
					isSub = false
					break
				}
			} else if days <= 369 {
				diff = data[j].Date.Sub(prevDate)
				days = diff.Hours() / 24
				if days > 369 {
					isSub = false
					break
				}
			}

			prevAmount = data[j].Amount
			prevDate = data[j].Date

		}

		if !isSub {
			continue
		}

		var interval string
		var next_due time.Time
		status := "paused"

		if days <= 10 {
			interval = "weekly"
			next_due = data[len(data)-1].Date.AddDate(0, 0, 7)
		} else if days <= 33 {
			interval = "monthly"
			next_due = data[len(data)-1].Date.AddDate(0, 1, 0)
		} else if days <= 369 {
			interval = "yearly"
			next_due = data[len(data)-1].Date.AddDate(1, 0, 0)
		}

		if interval == "weekly" {
			if time.Since(data[len(data)-1].Date).Hours()/24 <= 10 {
				status = "active"
			}
		} else if interval == "monthly" {
			if time.Since(data[len(data)-1].Date).Hours()/24 <= 33 {
				status = "active"
			}
		} else if interval == "yearly" {
			if time.Since(data[len(data)-1].Date).Hours()/24 <= 369 {
				status = "active"
			}
		} else {
			status = "paused"
		}

		exists, err := apiCfg.DB.SubscriptionExists(r.Context(), database.SubscriptionExistsParams{
			UserID:     user.ID,
			MerchantID: validMerchIds[i],
		})
		if err != nil {
			respondWithError(w, 400, "error in checking for subscription")
			return
		}

		if !exists {
			_, err = apiCfg.DB.CreateSubscription(r.Context(), database.CreateSubscriptionParams{
				UserID:     user.ID,
				MerchantID: validMerchIds[i],
				Amount:     data[0].Amount,
				Interval:   interval,
				LastPaidDate: sql.NullTime{
					Time:  data[len(data)-1].Date,
					Valid: true,
				},
				NextDueDate: sql.NullTime{
					Time:  next_due,
					Valid: true,
				},
				Status: status,
			})
			if err != nil {
				respondWithError(w, 400, "error in subscription creation")
				return
			}
		}
	}

	subscriptions, err := apiCfg.DB.ListUserSubscriptions(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "subscription fetch error")
		return
	}
	respondWithJson(w, 200, subscriptions)

}

func (apiCfg *apiConfig) handlerUpdateInterval(w http.ResponseWriter, r *http.Request, user database.User) {
	subId := chi.URLParam(r, "sub_id")
	subID, err := strconv.Atoi(subId)
	if err != nil {
		respondWithError(w, 400, "subscription does not exist, invalid URL")
		return
	}

	lpdInt, err := apiCfg.DB.GetSubscriptionLastPaidDateAndInterval(r.Context(), int32(subID))
	if err != nil {
		respondWithError(w, 400, "error in getting subscription details")
		return
	}

	type Parameters struct {
		Interval string `json:"interval"`
	}

	decoder := json.NewDecoder(r.Body)
	params := Parameters{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "error in decoding json")
		return
	}

	type Resp struct {
		Msg string `json:"msg"`
	}

	if params.Interval == lpdInt.Interval {
		respondWithJson(w, 200, Resp{Msg: fmt.Sprintf("Interval is already set to: %v", lpdInt.Interval)})
		return
	}

	var nextDue time.Time

	if params.Interval == "weekly" {
		nextDue = lpdInt.LastPaidDate.Time.AddDate(0, 0, 7)
	} else if params.Interval == "monthly" {
		nextDue = lpdInt.LastPaidDate.Time.AddDate(0, 1, 0)
	} else if params.Interval == "yearly" {
		nextDue = lpdInt.LastPaidDate.Time.AddDate(1, 0, 0)
	}

	sub, err := apiCfg.DB.UpdateSubscriptionInterval(r.Context(), database.UpdateSubscriptionIntervalParams{
		ID:       int32(subID),
		Interval: params.Interval,
		NextDueDate: sql.NullTime{
			Time:  nextDue,
			Valid: true,
		},
	})
	if err != nil {
		respondWithError(w, 400, "error in interval updation")
	}

	respondWithJson(w, 200, sub)

}
