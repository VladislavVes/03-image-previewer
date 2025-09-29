package handlers

import (
	"fmt"
	"net/http"
)

func HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, err := w.Write([]byte(`{"status":"ok"}`))
		if err != nil {
			fmt.Printf("Failed to write response: %v\n", err)
			return
		}
	}
}
