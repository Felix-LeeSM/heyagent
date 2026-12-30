package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/genai"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func attachNoteLanguage(note map[string]any, languages map[string]string) {
	if personaID, ok := note["persona"].(string); ok {
		if lang := languages[personaID]; lang != "" {
			note["language"] = lang
		}
	}
}

func (a API) RegisterNotes(mux *http.ServeMux, languages map[string]string) {
	handler := a.Guard(false, func(w http.ResponseWriter, r *http.Request, user auth.Account) {
		a.notes(w, r, user, languages)
	})
	mux.HandleFunc("GET /api/notes", handler)
	mux.HandleFunc("GET /api/notes/{id}", handler)
	mux.HandleFunc("POST /api/notes", handler)
	mux.HandleFunc("PUT /api/notes/{id}", handler)
	mux.HandleFunc("DELETE /api/notes/{id}", handler)
}

func (a API) RegisterNoteExplain(mux *http.ServeMux, languages map[string]string, client genai.Client, model string, fixedModel bool) {
	mux.HandleFunc("POST /api/notes/{id}/explain", a.Guard(false, func(w http.ResponseWriter, r *http.Request, user auth.Account) {
		w.Header().Set("Cache-Control", "private, no-store")
		parsed, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || parsed < 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if client == nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
		defer cancel()
		selected := model
		if explicit := a.Budget.ExplicitModelFor(ctx, "note"); explicit != "" {
			selected = explicit
		} else if !fixedModel {
			selected = a.Budget.ModelFor(ctx, "note", model)
		}
		note, err := a.Mail.ExplainVocabNote(ctx, client, selected, user.ID, parsed, languages)
		if errors.Is(err, mail.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		attachNoteLanguage(note, languages)
		respond(w, note)
	}))
}

func (a API) notes(w http.ResponseWriter, r *http.Request, user auth.Account, languages map[string]string) {
	ctx := r.Context()
	if r.Method == http.MethodPost {
		var body struct {
			LetterID    string `json:"letterId"`
			Paragraph   int    `json:"paragraph"`
			Sentence    int    `json:"sentence"`
			Language    string `json:"language"`
			Text        string `json:"text"`
			Suggestion  string `json:"suggestion"`
			Example     string `json:"example"`
			Explanation string `json:"explanation"`
		}
		dec := json.NewDecoder(io.LimitReader(r.Body, 4096))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var letterID int64
		if body.LetterID != "" {
			parsed, err := strconv.ParseInt(body.LetterID, 10, 64)
			if err != nil || parsed < 1 {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			letterID = parsed
		}
		note, err := a.Mail.CreateVocabNote(ctx, user.ID, mail.VocabInput{
			LetterID:    letterID,
			Paragraph:   body.Paragraph,
			Sentence:    body.Sentence,
			Language:    body.Language,
			Text:        body.Text,
			Suggestion:  body.Suggestion,
			Example:     body.Example,
			Explanation: body.Explanation,
		})
		if errors.Is(err, mail.ErrInvalid) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if errors.Is(err, mail.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		attachNoteLanguage(note, languages)
		respond(w, note)
		return
	}
	var id int64
	if value := r.PathValue("id"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		id = parsed
	}
	if r.Method == http.MethodPut || r.Method == http.MethodDelete {
		err := a.Mail.SetNoteSaved(ctx, user.ID, id, r.Method == http.MethodPut)
		if errors.Is(err, mail.ErrNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	notes, err := a.Mail.ListNotes(ctx, user.ID, id)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	for _, note := range notes {
		attachNoteLanguage(note, languages)
	}
	if id > 0 {
		if len(notes) != 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		respond(w, notes[0])
		return
	}
	respond(w, notes)
}
