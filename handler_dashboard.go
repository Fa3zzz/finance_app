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

	topCats, err := apiCfg.DB.GetCatergoriesAndAmounts(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "error in fetching dashboard stats")
		return
	}
	for i := 0; i < len(topCats); i++ {
		res = append(res, fmt.Sprintf("Category : %v, Amount spent: %v", topCats[i].Category, topCats[i].TotalSpent))
	}

	topFiveCats, err := apiCfg.DB.GetTopFiveCategoriesAndAmounts(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "error in resolving dashboard for categories")
		return
	}

	for i := 0; i < len(topFiveCats); i++ {
		res = append(res, fmt.Sprintf("%v) Category : %v, Amount spent: %v", i+1, topFiveCats[i].Category, topFiveCats[i].TotalSpent))
	}

	incomeByMonth, err := apiCfg.DB.IncomeByMonthForLastSixMonths(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "error in fetching income for the user")
		return
	}

	for _, income := range incomeByMonth {
		res = append(res, fmt.Sprintf("Month: %v, Income: %v", income.Month, income.TotalIncome))
	}

	expenseByMonth, err := apiCfg.DB.ExpenseByMonthForLastSixMonths(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "error in fetching user expenses")
		return
	}

	for _, exp := range expenseByMonth {
		res = append(res, fmt.Sprintf("Month :%v, Expense: %v", exp.Month, exp.TotalExpense))
	}

	for i := 0; i < len(incomeByMonth); i++ {
		res = append(res, fmt.Sprintf("Month: %v, Savings: %v", incomeByMonth[i].Month, incomeByMonth[i].TotalIncome-expenseByMonth[i].TotalExpense))
	}

	subs, err := apiCfg.DB.ActiveSubscriptionsCountAndTotalAmount(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 400, "error in fetching user subscriptions")
		return
	}

	res = append(res, fmt.Sprintf("Active subscriptions: %v, total cost for all the subscriptions: %v", subs.TotalSubscriptions, subs.TotalAmount))

	respondWithJson(w, 200, res)

}
