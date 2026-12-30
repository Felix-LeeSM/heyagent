package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	authstore "github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/genai"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
)

type Controls struct {
	API
	Ledger billing.Ledger
	Worker mail.Worker
}

func (c Controls) Register(mux *http.ServeMux) {
	for _, path := range []string{"POST /api/admin/invites", "POST /api/admin/recovery-codes"} {
		mux.HandleFunc(path, c.Guard(true, c.code))
	}
	mux.HandleFunc("PATCH /api/admin/settings", c.Guard(true, c.settings))
	mux.HandleFunc("POST /api/admin/reply-jobs/{id}/{action}", c.Guard(true, c.job))
	mux.HandleFunc("PATCH /api/admin/world/{id}/pause", c.Guard(true, c.world))
	mux.HandleFunc("POST /api/admin/world/{id}/tick", c.Guard(true, c.world))
	mux.HandleFunc("PATCH /api/admin/world/{id}/scene", c.Guard(true, c.updateScene))
	mux.HandleFunc("PUT /api/admin/world/{id}/seasons", c.Guard(true, c.updateSeasons))
	mux.HandleFunc("PATCH /api/admin/world/{id}/episodes/{seq}", c.Guard(true, c.updateEpisode))
	mux.HandleFunc("DELETE /api/admin/world/{id}/episodes/{seq}", c.Guard(true, c.deleteEpisode))
	mux.HandleFunc("PUT /api/admin/personas/{id}/override", c.Guard(true, c.upsertOverride))
	mux.HandleFunc("DELETE /api/admin/personas/{id}/override", c.Guard(true, c.deleteOverride))
	mux.HandleFunc("POST /api/admin/personas/{id}/dry-run", c.Guard(true, c.dryRun))
}

func decodeAdmin(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	return true
}

func decodeOptionalAdmin(w http.ResponseWriter, r *http.Request, v any) bool {
	if r.Body == nil {
		return true
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 8192))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	if strings.TrimSpace(string(raw)) == "" {
		return true
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	return true
}

func respondConflict(w http.ResponseWriter, reason string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(map[string]string{"reason": reason})
}

func (c Controls) findRosterSheet(id string) (persona.Sheet, bool) {
	for _, s := range c.Worker.World.Roster {
		if id != "" && s.PersonaID == id {
			return s, true
		}
	}
	return persona.Sheet{}, false
}

func (c Controls) code(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	var err error
	if r.URL.Path == "/api/admin/invites" {
		err = c.Accounts.CreateInvite(r.Context(), token)
	} else {
		var body struct{ User string }
		if !decodeAdmin(w, r, &body) {
			return
		}
		id, e := strconv.ParseInt(body.User, 10, 64)
		if e != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		err = c.Accounts.CreateRecoveryCode(r.Context(), token, id)
	}
	if errors.Is(err, authstore.ErrConflict) {
		w.WriteHeader(http.StatusConflict)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, map[string]string{"code": token})
}

func (c Controls) allowedModels() []string {
	if len(c.Ledger.Rates) > 0 {
		out := make([]string, 0, len(c.Ledger.Rates))
		for name := range c.Ledger.Rates {
			if name != "" {
				out = append(out, name)
			}
		}
		return out
	}
	if c.Worker.World.Model != "" {
		return []string{c.Worker.World.Model}
	}
	return nil
}

func (c Controls) settings(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	var body struct {
		Limit       *int64
		Models      []string
		ModelRoutes *budget.ModelRoutes
		Paused      *bool
	}
	if !decodeAdmin(w, r, &body) {
		return
	}
	valid, err := budget.ValidateSettingsWithRoutes(body.Limit, body.Models, body.ModelRoutes, body.Paused, c.allowedModels()...)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := c.Ledger.ConfigureWithRoutes(r.Context(), valid.Limit, valid.Models, valid.Routes, valid.Paused); err != nil {
		if errors.Is(err, budget.ErrLimit) {
			w.WriteHeader(http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) job(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	action := r.PathValue("action")
	if err != nil || (action != "retry" && action != "abandon") {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = c.Mail.AdminTransitionJob(r.Context(), id, action, c.Worker.World.Roster, c.Worker.World.Clock())
	if errors.Is(err, mail.ErrConflict) {
		w.WriteHeader(http.StatusConflict)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) world(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id := r.PathValue("id")
	for i, s := range c.Worker.World.Roster {
		if s.PersonaID != id {
			continue
		}
		if r.Method == http.MethodPost {
			var body struct {
				ClearBackoff bool `json:"clearBackoff"`
			}
			if !decodeOptionalAdmin(w, r, &body) {
				return
			}
			if c.Worker.World.Model == "" {
				respondConflict(w, "worker_disabled")
				return
			}
			mode := "manual"
			if body.ClearBackoff {
				mode = "manual_force"
			}
			if err := c.Worker.World.Tick(r.Context(), i, mode); err != nil {
				switch {
				case errors.Is(err, public.ErrPaused):
					respondConflict(w, "paused")
				case errors.Is(err, public.ErrRetrying):
					respondConflict(w, "retrying")
				case errors.Is(err, public.ErrSchedulerInactive):
					respondConflict(w, "scheduler_inactive")
				case errors.Is(err, budget.ErrLimit):
					respondConflict(w, "budget_limit")
				case errors.Is(err, public.ErrUnavailable):
					respondConflict(w, "unavailable")
				case errors.Is(err, gemini.ErrTemporary), errors.Is(err, gemini.ErrResponse), errors.Is(err, gemini.ErrConfig):
					respondConflict(w, "ai_error")
				default:
					w.WriteHeader(http.StatusServiceUnavailable)
				}
				return
			}
		} else {
			var body struct{ Paused *bool }
			if !decodeAdmin(w, r, &body) {
				return
			}
			if body.Paused == nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			err := c.World.SetPaused(r.Context(), id, *body.Paused)
			if errors.Is(err, public.ErrNotFound) {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			if errors.Is(err, public.ErrConflict) {
				w.WriteHeader(http.StatusConflict)
				return
			}
			if err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (c Controls) updateScene(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id := r.PathValue("id")
	if _, ok := c.findRosterSheet(id); !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var body struct {
		Headline string              `json:"headline"`
		Goal     *string             `json:"goal"`
		Anchors  public.AdminAnchors `json:"anchors"`
	}
	if !decodeAdmin(w, r, &body) {
		return
	}
	err := c.World.UpdateScene(r.Context(), id, body.Headline, body.Goal, body.Anchors)
	if errors.Is(err, public.ErrInvalid) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if errors.Is(err, public.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) updateSeasons(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id := r.PathValue("id")
	if _, ok := c.findRosterSheet(id); !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var body struct {
		Digests []world.SeasonDigest `json:"digests"`
	}
	if !decodeAdmin(w, r, &body) {
		return
	}
	err := c.World.UpdateSeasonDigests(r.Context(), id, body.Digests)
	if errors.Is(err, public.ErrInvalid) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if errors.Is(err, public.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) updateEpisode(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id := r.PathValue("id")
	if _, ok := c.findRosterSheet(id); !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	seq, err := strconv.ParseInt(r.PathValue("seq"), 10, 64)
	if err != nil || seq <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var body struct {
		Text      string   `json:"text"`
		Milestone *string  `json:"milestone"`
		Keywords  []string `json:"keywords"`
	}
	if !decodeAdmin(w, r, &body) {
		return
	}
	err = c.World.UpdateEpisode(r.Context(), id, seq, body.Text, body.Milestone, body.Keywords)
	if errors.Is(err, public.ErrInvalid) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if errors.Is(err, public.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) deleteEpisode(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id := r.PathValue("id")
	if _, ok := c.findRosterSheet(id); !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	seq, err := strconv.ParseInt(r.PathValue("seq"), 10, 64)
	if err != nil || seq <= 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	err = c.World.DeleteEpisode(r.Context(), id, seq)
	if errors.Is(err, public.ErrNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if errors.Is(err, public.ErrInvalid) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) upsertOverride(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	base, ok := c.findRosterSheet(r.PathValue("id"))
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var patch persona.OverridePatch
	if !decodeAdmin(w, r, &patch) {
		return
	}
	merged, err := c.World.UpsertOverride(r.Context(), base, patch)
	if errors.Is(err, public.ErrInvalid) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	respond(w, personaDetailView(merged, true))
}

func (c Controls) deleteOverride(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	id := r.PathValue("id")
	if _, ok := c.findRosterSheet(id); !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err := c.World.DeleteOverride(r.Context(), id); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c Controls) dryRun(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	base, ok := c.findRosterSheet(r.PathValue("id"))
	if !ok {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	var body struct {
		Stage    int                    `json:"stage"`
		Letter   string                 `json:"letter"`
		Override *persona.OverridePatch `json:"override"`
	}
	if !decodeAdmin(w, r, &body) {
		return
	}
	letter := strings.TrimSpace(body.Letter)
	if body.Stage < 1 || body.Stage > 3 || letter == "" || utf8.RuneCountInString(letter) > 2000 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if c.Worker.World.Model == "" || c.Worker.World.Client == nil {
		respondConflict(w, "worker_disabled")
		return
	}
	sheet, _, err := c.World.EffectiveSheet(r.Context(), base)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if body.Override != nil {
		sheet, err = sheet.ApplyOverride(*body.Override)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
	}
	prompt := fmt.Sprintf("Dry-run admin test reply in %s at tone stage %d. Follow the character sheet and keep personal address, contact details, and in-person meetups off-limits. Return JSON {\"reply\":\"...\"} with natural pen pal reply text.\n%s\n\nIncoming test letter:\n%s",
		sheet.Profile.PrimaryLanguage, body.Stage, sheet.Prompt(body.Stage), letter)
	if len(prompt) > 20000 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	activeModel := c.Ledger.ModelFor(r.Context(), "reply", c.Worker.World.Model)
	bounded, cancel := context.WithTimeout(r.Context(), 130*time.Second)
	defer cancel()
	data, err := c.Worker.World.Client.GenerateWith(bounded, genai.Request{
		Text: prompt,
		Call: billing.Call{
			DryRun:  true,
			Persona: sheet.PersonaID,
			Model:   activeModel,
			Reason:  "admin_dry_run",
			Attempt: 1,
		},
	}, nil)
	if err != nil {
		switch {
		case errors.Is(err, budget.ErrLimit):
			respondConflict(w, "budget_limit")
		case errors.Is(err, gemini.ErrTemporary), errors.Is(err, gemini.ErrResponse), errors.Is(err, gemini.ErrConfig):
			respondConflict(w, "ai_error")
		default:
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		return
	}
	var parsed struct {
		Reply string `json:"reply"`
	}
	if json.Unmarshal(data, &parsed) != nil || strings.TrimSpace(parsed.Reply) == "" {
		respondConflict(w, "ai_error")
		return
	}
	respond(w, map[string]string{
		"reply":  strings.TrimSpace(parsed.Reply),
		"model":  activeModel,
		"prompt": sheet.Prompt(body.Stage),
	})
}
