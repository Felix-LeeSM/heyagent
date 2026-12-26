package httpapi

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/jackc/pgx/v5"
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
}
func decodeAdmin(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	return true
}

func (c Controls) code(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	raw := make([]byte, 32)
	_, _ = rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	var err error
	if r.URL.Path == "/api/admin/invites" {
		_, err = c.Accounts.Pool.Exec(r.Context(), "INSERT INTO invite_codes(code_hash,expires_at) VALUES($1,now()+interval '24 hours')", auth.Digest(token))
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
		_, err = c.Accounts.Pool.Exec(r.Context(), "INSERT INTO recovery_codes(code_hash,user_id,expires_at) VALUES($1,$2,now()+interval '15 minutes')", auth.Digest(token), id)
	}
	if err != nil {
		w.WriteHeader(http.StatusConflict)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respond(w, map[string]string{"code": token})
}

func (c Controls) settings(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	var body struct {
		Limit  *int64
		Models []string
		Paused *bool
	}
	if !decodeAdmin(w, r, &body) {
		return
	}
	if body.Limit == nil || body.Paused == nil || body.Models == nil || *body.Limit < 0 || len(body.Models) > 1 || len(body.Models) == 1 && (body.Models[0] == "" || body.Models[0] != c.Worker.World.Model) || !*body.Paused && len(body.Models) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := c.Ledger.Configure(r.Context(), *body.Limit, body.Models, *body.Paused); err != nil {
		w.WriteHeader(http.StatusConflict)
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
	ctx := r.Context()
	err = pgx.BeginFunc(ctx, c.Accounts.Pool, func(tx pgx.Tx) error {
		var thread int64
		var person string
		if err := tx.QueryRow(ctx, `SELECT t.id,t.persona_id FROM threads t JOIN reply_jobs j ON t.id=j.thread_id WHERE j.id=$1 AND j.status IN ('failed_hold','budget_hold') FOR UPDATE OF t,j`, id).Scan(&thread, &person); err != nil {
			return err
		}
		status := "queued"
		if action == "abandon" {
			status = "abandoned"
		}
		if _, err := tx.Exec(ctx, `UPDATE reply_jobs SET status=$2,attempt_count=0,lease_generation=lease_generation+1,lease_until=NULL,next_attempt_at=now(),last_error_code=NULL WHERE id=$1`, id, status); err != nil {
			return err
		}
		if action == "retry" {
			return nil
		}
		for _, s := range c.Worker.World.Roster {
			if person == s.PersonaID {
				return mail.Queue(ctx, tx, thread, s, c.Worker.World.Clock())
			}
		}
		return pgx.ErrNoRows
	})
	if err != nil {
		w.WriteHeader(http.StatusConflict)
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
			if c.Worker.World.Model == "" || c.Worker.World.Tick(r.Context(), i, "manual") != nil {
				w.WriteHeader(http.StatusConflict)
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
			_, err := c.Accounts.Pool.Exec(r.Context(), `UPDATE persona_world_state SET status=CASE WHEN $2 THEN 'paused' WHEN next_attempt_at IS NOT NULL THEN 'retrying' ELSE 'ok' END,lease_generation=lease_generation+1,lease_until=NULL WHERE persona_id=$1 AND (status='paused')<>$2`, id, *body.Paused)
			if err != nil {
				w.WriteHeader(http.StatusConflict)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}
