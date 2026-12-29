package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
)

func (a API) RegisterSearch(mux *http.ServeMux, provider gemini.Client, model string) {
	mux.HandleFunc("POST /api/threads/{id}/search/{letter}", a.Guard(false, func(w http.ResponseWriter, r *http.Request, user auth.Account) {
		w.Header().Set("Cache-Control", "private, no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		result, err := a.Mail.SearchWorks(ctx, provider, model, user.ID, r.PathValue("id"), r.PathValue("letter"))
		if err != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		respond(w, result)
	}))
}
