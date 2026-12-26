package httpapi

import (
	"net/http"
	"strconv"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/jackc/pgx/v5"
)

func (a API) RegisterAlerts(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/notifications", a.Guard(false, a.alerts))
	mux.HandleFunc("PUT /api/notifications/read-all", a.Guard(false, a.readAllAlerts))
	mux.HandleFunc("PUT /api/notifications/{id}", a.Guard(false, a.alerts))
}

func (a API) readAllAlerts(w http.ResponseWriter, r *http.Request, user auth.Account) {
	if _, err := a.Accounts.Pool.Exec(r.Context(), "UPDATE notifications SET read_at=coalesce(read_at,now()) WHERE user_id=$1 AND read_at IS NULL", user.ID); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a API) alerts(w http.ResponseWriter, r *http.Request, user auth.Account) {
	ctx := r.Context()
	pool := a.Accounts.Pool
	if r.Method == http.MethodPut {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		tag, err := pool.Exec(ctx, "UPDATE notifications SET read_at=coalesce(read_at,now()) WHERE user_id=$1 AND id=$2", user.ID, id)
		if err != nil || tag.RowsAffected() != 1 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	rows, err := pool.Query(ctx, `SELECT jsonb_build_object('id',n.id::text,'persona',t.persona_id,'kind',n.kind,'created',n.created_at,'read',n.read_at IS NOT NULL)
FROM notifications n LEFT JOIN threads t ON t.id=n.thread_id AND t.user_id=n.user_id WHERE n.user_id=$1 ORDER BY n.created_at DESC,n.id DESC`, user.ID)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	items, err := pgx.CollectRows(rows, pgx.RowTo[map[string]any])
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	unread := 0
	for _, item := range items {
		if item["read"] == false {
			unread++
		}
	}
	respond(w, map[string]any{"items": items, "unread": unread})
}
