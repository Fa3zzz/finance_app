package auth

import (
	"errors"
	"net/http"
	"strings"
)

func GetApiKey(Headers http.Header) (string, error) {
	val := Headers.Get("Authorization")
	if val == "" {
		return "", errors.New("no auth info found, please log in")
	}
	vals := strings.Split(val, " ")
	if len(vals) != 2 {
		return "", errors.New("malformed auth header")
	}
	if vals[0] != "ApiKey" {
		return "", errors.New("malformed first part of auth header")
	}
	return vals[1], nil
}
