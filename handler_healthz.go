package main

import "net/http"

func handlerHealthz(w http.ResponseWriter, r *http.Request) {
	type Resp struct {
		Health string
	}
	respondWithJson(w, 200, Resp{
		Health: "Green",
	})
}
