package main

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/Fa3zzz/finance_app/internal/auth"
	"github.com/Fa3zzz/finance_app/internal/database"
)

type authedHandler func(http.ResponseWriter, *http.Request, database.User)

func (apiCfg *apiConfig) middlewareAuth(handler authedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		apiKey, err := auth.GetApiKey(r.Header)
		if err != nil {
			respondWithError(w, 404, fmt.Sprintf("auth error: %v", err))
			return
		}

		apiKeyNull := sql.NullString{
			String: apiKey,
			Valid:  true,
		}

		user, err := apiCfg.DB.GetUserByAPIKey(r.Context(), apiKeyNull)
		if err != nil {
			respondWithError(w, 404, fmt.Sprintf("user does not exist:%v", err))
			return
		}

		handler(w, r, user)

	}
}
