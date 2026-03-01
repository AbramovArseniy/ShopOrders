package utils

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
)

var (
	ErrorNotFound     = fmt.Errorf("not found")
	ErrorUnauthorized = fmt.Errorf("unauthorized")
	ErrorBadRequest   = fmt.Errorf("bad request")
	ErrorForbidden    = fmt.Errorf("forbidden")
)

const (
	UserIdContextKey = "userId"
)

func Wrap[R any, D any](handler func(*http.Request, R) (D, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var rbo R
		err := json.NewDecoder(r.Body).Decode(&rbo)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Println("Error while decoding request:", err.Error())
			return
		}
		ctx := context.WithValue(r.Context(), UserIdContextKey, int64(1))
		r = r.WithContext(ctx)
		resp, err := handler(r, rbo)
		if err != nil {
			w.WriteHeader(errToHttpCode(err))
			log.Println("Error while handling request:", err.Error())
			return
		}
		respBytes, err := json.Marshal(resp)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Println("Error while encoding response:", err.Error())
			return
		}
		_, err = w.Write(respBytes)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Println("Error while writing response body:", err.Error())
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func errToHttpCode(err error) int {
	if errors.Is(err, ErrorNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, ErrorUnauthorized) {
		return http.StatusUnauthorized
	}
	if errors.Is(err, ErrorBadRequest) {
		return http.StatusBadRequest
	}
	if errors.Is(err, ErrorForbidden) {
		return http.StatusForbidden
	}
	return http.StatusInternalServerError
}
