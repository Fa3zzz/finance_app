package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/Fa3zzz/finance_app/internal/database"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal(".env file not found.")
	}

	portStr := os.Getenv("PORT")
	if portStr == "" {
		log.Fatal("PORT not found")
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		log.Fatal("RB_URL not found")
	}

	conn, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatal("error in database connection")
	}
	err = conn.Ping()
	if err != nil {
		log.Fatal("error, unable to ping to the database")
	}

	apiCfg := apiConfig{
		DB: database.New(conn),
	}

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"POST", "GET", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"LINK"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	heathzRouter := chi.NewRouter()
	heathzRouter.Get("/health", handlerHealthz)

	userRouter := chi.NewRouter()
	userRouter.Post("/users", apiCfg.handlerCreateUser)
	userRouter.Post("/login", apiCfg.handlerUserLogin)
	userRouter.Get("/me", apiCfg.middlewareAuth(apiCfg.hanlderReturnAuthenticatedUser))

	bankAccountRouter := chi.NewRouter()
	bankAccountRouter.Post("/accounts", apiCfg.middlewareAuth(apiCfg.handlerCreateBankAccount))
	bankAccountRouter.Get("/accounts", apiCfg.middlewareAuth(apiCfg.handlerGetAllUserAccounts))
	bankAccountRouter.Delete("/accounts/{acc_id}", apiCfg.middlewareAuth(apiCfg.handlerDeleteAccount))

	transactionsRouter := chi.NewRouter()
	transactionsRouter.Post("/accounts/{acc_id}/transactions", apiCfg.middlewareAuth(apiCfg.handlerAddTransactions))
	transactionsRouter.Get("/transactions", apiCfg.middlewareAuth(apiCfg.handlerGetAllTransactions))
	transactionsRouter.Patch("/transactions/{t_id}", apiCfg.middlewareAuth(apiCfg.handlerEditTransaction))
	transactionsRouter.Delete("/transactions/{t_id}", apiCfg.middlewareAuth(apiCfg.hanlderDeleteTransactions))
	transactionsRouter.Patch("/transactions/{trans_id}/assign-merchant/{mer_id}", apiCfg.middlewareAuth(apiCfg.handlerResolveMerchantNormalization))

	merchantRouter := chi.NewRouter()
	merchantRouter.Get("/merchants", apiCfg.middlewareAuth(apiCfg.handlerListAllNomalizedMerchants))
	merchantRouter.Post("/merchants", apiCfg.middlewareAuth(apiCfg.handlerCreateMerchant))
	merchantRouter.Post("/merchants/{mer_id}/aliases", apiCfg.middlewareAuth(apiCfg.handlerAddAliasToMerchant))

	subRouter := chi.NewRouter()
	subRouter.Get("/subscriptions", apiCfg.middlewareAuth(apiCfg.handlerGetAllSubscriptions))
	subRouter.Patch("/subscriptions/{sub_id}/cancel", apiCfg.middlewareAuth(apiCfg.handlerCancelSubscription))
	subRouter.Patch("/subscriptions/{sub_id}", apiCfg.middlewareAuth(apiCfg.handlerUpdateInterval))

	budRouter := chi.NewRouter()
	budRouter.Post("/budgets", apiCfg.middlewareAuth(apiCfg.handlerCreateMonthlyBudget))
	budRouter.Get("/budgets", apiCfg.middlewareAuth(apiCfg.handlerListBudgetsAndUsage))
	budRouter.Patch("/budgets/{bud_id}", apiCfg.middlewareAuth(apiCfg.handlerUpdateBudgetAmount))
	budRouter.Delete("/budgets/{bud_id}", apiCfg.middlewareAuth(apiCfg.handlerDeleteBudget))

	insightsRouter := chi.NewRouter()
	insightsRouter.Get("/insights", apiCfg.middlewareAuth(apiCfg.handlerGiveInsights))

	dashRouter := chi.NewRouter()
	dashRouter.Get("/dashboard", apiCfg.middlewareAuth(apiCfg.handlerDashboard))

	router.Mount("/healthz", heathzRouter)
	router.Mount("/users", userRouter)
	router.Mount("/account", bankAccountRouter)
	router.Mount("/transactions", transactionsRouter)
	router.Mount("/mer", merchantRouter)
	router.Mount("/sub", subRouter)
	router.Mount("/bud", budRouter)
	router.Mount("/ins", insightsRouter)
	router.Mount("/dash", dashRouter)

	srvr := &http.Server{
		Handler: router,
		Addr:    ":" + portStr,
	}

	log.Printf("server starting on:%v", portStr)
	err = srvr.ListenAndServe()
	if err != nil {
		log.Fatal("error in starting the server..")
	}

}
