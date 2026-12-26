package httpapi

import (
	"net/http"
	"strconv"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/jackc/pgx/v5"
)

func (a API) RegisterNotes(mux *http.ServeMux, languages map[string]string) {
	handler := a.Guard(false, func(w http.ResponseWriter, r *http.Request, user auth.Account) {
		a.notes(w, r, user, languages)
	})
	mux.HandleFunc("GET /api/notes", handler)
	mux.HandleFunc("GET /api/notes/{id}", handler)
	mux.HandleFunc("PUT /api/notes/{id}", handler)
	mux.HandleFunc("DELETE /api/notes/{id}", handler)
}

const ownedNotes = ` FROM letter_notes n JOIN threads t ON t.id=n.thread_id JOIN letters l ON l.id=n.letter_id
LEFT JOIN saved_notes s ON s.letter_note_id=n.id AND s.user_id=t.user_id
WHERE t.user_id=$1 AND n.visible_at<=now() AND l.delivered_at<=now() `

func (a API) notes(w http.ResponseWriter, r *http.Request, user auth.Account, languages map[string]string) {
	ctx := r.Context()
	p := a.Accounts.Pool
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
		query := "INSERT INTO saved_notes(user_id,thread_id,letter_note_id) SELECT t.user_id,t.id,n.id" + ownedNotes + " AND n.id=$2 ON CONFLICT DO NOTHING"
		if r.Method == http.MethodDelete {
			query = "DELETE FROM saved_notes WHERE user_id=$1 AND letter_note_id=$2"
		}
		tag, err := p.Exec(ctx, query, user.ID, id)
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if tag.RowsAffected() == 0 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	rows, err := p.Query(ctx, `SELECT jsonb_build_object('id',n.id::text,'persona',t.persona_id,'kind',n.kind,'original',n.original_text,
'context',coalesce((SELECT string_agg(s,' ') FROM jsonb_array_elements_text(CASE WHEN jsonb_typeof(l.paragraphs->(n.paragraph_index-1))='array' THEN l.paragraphs->(n.paragraph_index-1) ELSE '[]'::jsonb END) s),''),
'suggestion',n.suggestion,'alternative',n.alt_suggestion,'tone',n.tone_label,'explanation',n.explanation,'saved',s.user_id IS NOT NULL)`+ownedNotes+
		" AND (($2::bigint=0 AND s.user_id IS NOT NULL) OR n.id=$2) ORDER BY n.visible_at DESC,n.id DESC", user.ID, id)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	notes, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	if notes == nil {
		notes = []map[string]any{}
	}
	for _, note := range notes {
		if personaID, ok := note["persona"].(string); ok {
			if lang := languages[personaID]; lang != "" {
				note["language"] = lang
			}
		}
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
