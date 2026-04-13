package auth

import (
	"fmt"
	"net/http"
)

type CallbackResult struct {
	Code  string
	State string
	Error string
}

func NewCallbackHandler(results chan<- CallbackResult) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result := CallbackResult{
			Code:  r.URL.Query().Get("code"),
			State: r.URL.Query().Get("state"),
			Error: r.URL.Query().Get("error"),
		}

		if result.Code == "" && result.State == "" && result.Error == "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintln(w, "Missing Slack OAuth callback parameters.")
			return
		}

		select {
		case results <- result:
		default:
		}

		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if result.Error != "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, "Slack OAuth returned an error: %s\n", result.Error)
			return
		}
		_, _ = fmt.Fprintln(w, "Slack OAuth callback received. You can return to the client.")
	})
}
