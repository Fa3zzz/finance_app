package main

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"net/http"

	"github.com/Fa3zzz/finance_app/internal/database"
	"github.com/shopspring/decimal"
)

func (apiCfg *apiConfig) handlerGiveInsights(w http.ResponseWriter, r *http.Request, user database.User) {
	trans, err := apiCfg.DB.GetLastMonthTransactionsByCategory(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "error fetching user data..")
		return
	}

	for i := 0; i < len(trans); i++ {
		thisMonth, err := apiCfg.DB.GetThisMonthTotalForCategory(r.Context(), database.GetThisMonthTotalForCategoryParams{
			UserID:   user.ID,
			Category: trans[i].Category,
		})
		if err != nil {
			respondWithError(w, 400, "error getting user data for this month")
			return
		}

		last := float64(trans[i].TotalSpent) / 100.0
		current := float64(thisMonth) / 100.0

		percentSpent := ((current - last) / last) * 100

		// =============================
		// 1. SPENDING INSIGHTS
		// =============================
		if percentSpent > 0 { // overspending
			msg := fmt.Sprintf("You have spent %.2f%% more for %v this month", math.Abs(percentSpent), trans[i].Category.String)

			subID, validSub := getSubscriptionID(apiCfg, r.Context(), user.ID, trans[i].MerchantNormalizedID.Int32, trans[i].TotalSpent)

			// insert with ON CONFLICT ignoring duplicates
			_, _ = apiCfg.DB.CreateInsight(r.Context(), database.CreateInsightParams{
				UserID:            user.ID,
				Message:           msg,
				Severity:          "warning",
				Type:              "overspending",
				RelatedCategory:   trans[i].Category,
				RelatedMerchantID: trans[i].MerchantNormalizedID,
				RelatedSubscriptionID: sql.NullInt32{
					Int32: subID,
					Valid: validSub,
				},
			})

		} else if percentSpent < 0 { // saving
			msg := fmt.Sprintf("You have spent %.2f%% less this month for %v", math.Abs(percentSpent), trans[i].Category.String)

			subID, validSub := getSubscriptionID(apiCfg, r.Context(), user.ID, trans[i].MerchantNormalizedID.Int32, trans[i].TotalSpent)

			_, _ = apiCfg.DB.CreateInsight(r.Context(), database.CreateInsightParams{
				UserID:            user.ID,
				Message:           msg,
				Severity:          "info",
				Type:              "saving",
				RelatedCategory:   trans[i].Category,
				RelatedMerchantID: trans[i].MerchantNormalizedID,
				RelatedSubscriptionID: sql.NullInt32{
					Int32: subID,
					Valid: validSub,
				},
			})
		}

		// =============================
		// 2. BUDGET INSIGHTS
		// =============================
		budgetThisMonth, err := apiCfg.DB.GetBudgetByCategoryForThisMonth(r.Context(), database.GetBudgetByCategoryForThisMonthParams{
			UserID:   user.ID,
			Category: trans[i].Category.String,
		})

		if err != nil {
			// no budget exists — skip
			continue
		}

		amountNCount, err := apiCfg.DB.GetTotalTransactionAmountByCategoryForThisMonth(r.Context(), database.GetTotalTransactionAmountByCategoryForThisMonthParams{
			UserID:   user.ID,
			Category: trans[i].Category,
		})
		if err != nil {
			continue
		}

		correctAmount := float64(amountNCount.TotalSpent / 100)
		amountLeft := budgetThisMonth.AmountLimit.Sub(decimal.NewFromFloat(correctAmount))

		// Out of budget
		if amountLeft.Cmp(decimal.Zero) <= 0 {
			msg := fmt.Sprintf("You have run out of budget for %v this month.", trans[i].Category.String)

			subID, validSub := getSubscriptionID(apiCfg, r.Context(), user.ID, trans[i].MerchantNormalizedID.Int32, trans[i].TotalSpent)

			_, _ = apiCfg.DB.CreateInsight(r.Context(), database.CreateInsightParams{
				UserID:            user.ID,
				Message:           msg,
				Severity:          "critical",
				Type:              "overspending",
				RelatedCategory:   trans[i].Category,
				RelatedMerchantID: trans[i].MerchantNormalizedID,
				RelatedSubscriptionID: sql.NullInt32{
					Int32: subID,
					Valid: validSub,
				},
			})

		} else { // still have budget
			msg := fmt.Sprintf("You are left with %v amount under category %v for this month.", amountLeft, trans[i].Category.String)

			subID, validSub := getSubscriptionID(apiCfg, r.Context(), user.ID, trans[i].MerchantNormalizedID.Int32, trans[i].TotalSpent)

			_, _ = apiCfg.DB.CreateInsight(r.Context(), database.CreateInsightParams{
				UserID:            user.ID,
				Message:           msg,
				Severity:          "info",
				Type:              "saving",
				RelatedCategory:   trans[i].Category,
				RelatedMerchantID: trans[i].MerchantNormalizedID,
				RelatedSubscriptionID: sql.NullInt32{
					Int32: subID,
					Valid: validSub,
				},
			})
		}
	}

	// =============================
	// 3. Active subscriptions
	// =============================
	subs, err := apiCfg.DB.ListUserSubscriptions(r.Context(), user.ID)
	if err == nil {
		for j := 0; j < len(subs); j++ {
			msg := fmt.Sprintf("You have an active subscription of %v.", subs[j].Amount)

			_, _ = apiCfg.DB.CreateInsight(r.Context(), database.CreateInsightParams{
				UserID:   user.ID,
				Message:  msg,
				Severity: "warning",
				Type:     "overspending",
				RelatedMerchantID: sql.NullInt32{
					Int32: subs[j].MerchantID,
					Valid: true,
				},
				RelatedSubscriptionID: sql.NullInt32{
					Int32: subs[j].ID,
					Valid: true,
				},
			})
		}
	}

	ins, err := apiCfg.DB.GetInsightsByUserID(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "error in fetching user insights")
		return
	}

	respondWithJson(w, 200, ins)
}

func getSubscriptionID(apiCfg *apiConfig, ctx context.Context, userID int32, merchantID int32, totalSpent int64) (int32, bool) {
	sub, err := apiCfg.DB.GetSubscriptionByUserAndMerchant(ctx, database.GetSubscriptionByUserAndMerchantParams{
		UserID:     userID,
		MerchantID: merchantID,
		Amount:     decimal.NewFromFloat(float64(totalSpent) / 100),
	})

	if err != nil || sub == 0 {
		return 0, false
	}
	return sub, true
}
