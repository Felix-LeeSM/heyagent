package httpapi

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
)

func TestAuditScope(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO user_profiles(user_id,display_name,handle,bio,japanese_level,english_level) VALUES(1,'test','test','SECRET',1,1);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at,draft_payload) VALUES(1,1,now(),now(),'"SECRET"');
INSERT INTO persona_world_state(persona_id,local_date,next_tick_at) VALUES('a',current_date,now());
INSERT INTO ai_budget_ledger(purpose,trigger_reason,trigger_meta,persona_id,ref_id,attempt_no,model,tier,reserved_micros)
VALUES('world_tick','world_tick_manual','{"private":"SECRET"}','a',1,1,'test','flex',12)`); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	a := API{Accounts: store.Store{Pool: p}}
	a.RegisterAudit(mux, map[string]string{"a": "ja"})
	for _, id := range []int{1, 2} {
		token := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{byte(id & 255)}, 32))
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(token), id); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{"llm-calls", "world-status", "llm-calls?reason=world_tick_regular"} {
			req := httptest.NewRequestWithContext(ctx, "GET", "/api/admin/"+path, nil)
			req.Header.Set("Cookie", sessionCookie+"="+token)
			res := httptest.NewRecorder()
			mux.ServeHTTP(res, req)
			if id == 1 && res.Code != 401 || id == 2 && res.Code != 200 || strings.Contains(res.Body.String(), "SECRET") {
				t.Fatal(path, res.Code)
			}
			if id == 2 && (path == "llm-calls") != strings.Contains(res.Body.String(), "world_tick_manual") {
				t.Fatal("reason filter")
			}
		}
	}
}
