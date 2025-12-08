package main

import (
	"fmt"
	"net/http"

	"github.com/Fa3zzz/finance_app/internal/database"
)

func (apiCfg *apiConfig) handlerDashboard(w http.ResponseWriter, r *http.Request, user database.User) {
	res := make([]string, 0)
	cats := make([]string, 0)
	cats = append(cats, "income")
	cats = append(cats, "expense")
	var netSavings int64
	for i := 0; i < len(cats); i++ {
		amount, err := apiCfg.DB.GetTransactionAmountByTypeForThisMonth(r.Context(), database.GetTransactionAmountByTypeForThisMonthParams{
			UserID: user.ID,
			Type:   cats[i],
		})
		if err != nil {
			respondWithError(w, 400, "error processing transactions")
			return
		}
		res = append(res, fmt.Sprintf("your total %v for this month: %v", cats[i], amount/100))
		if i == 0 {
			netSavings += amount
		} else {
			netSavings -= amount
		}
	}

	res = append(res, fmt.Sprintf("your net savings of the month: %v", netSavings))

}
