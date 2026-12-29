package httpapi

import (
	"bytes"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/budget"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/genai/gemini"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
)

func TestSearchOwnerOnce(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id) VALUES(1),(2);
 INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
 INSERT INTO reply_jobs(id,thread_id,scheduled_write_at,deliver_at,status) VALUES(1,1,now(),now(),'delivered');
 INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at,reply_job_id,search_candidates)
 VALUES(1,1,1,'persona','[["PRIVATE"]]','PRIVATE',now(),now(),1,'[{"title":"Cloud","category":"film","city":"PRIVATE"}]')`); err != nil {
		t.Fatal(err)
	}
	tokens := map[int]string{}
	for _, id := range []int{1, 2} {
		token := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{byte(id & 255)}, 32))
		tokens[id] = token
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(token), id); err != nil {
			t.Fatal(err)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(r.Body)
		if err != nil || !strings.Contains(string(data), "Cloud") || strings.Contains(string(data), "PRIVATE") {
			t.Error("wrong search scope")
		}
		_, _ = w.Write([]byte(`{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"Film"}]},"groundingMetadata":{"webSearchQueries":["Cloud"],"searchEntryPoint":{"renderedContent":"<div>suggestions</div>"}}}],"usageMetadata":{"promptTokenCount":42,"candidatesTokenCount":8,"totalTokenCount":50,"serviceTier":"flex"}}`))
	}))
	defer srv.Close()
	dest, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	old := http.DefaultTransport
	http.DefaultTransport = localTransport{target: dest, base: srv.Client().Transport}
	defer func() { http.DefaultTransport = old }()
	const model = "gemini-3-test"
	l := billing.Ledger{Pool: p, Rates: budget.Rates{model: {Input: 10000, Output: 10000}}}
	if err = l.Configure(ctx, 1000000, []string{model}, false); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}}.RegisterSearch(mux, gemini.New(l, "synthetic"), model)
	request := func(id int) int {
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/threads/a/search/1", nil)
		r.Header.Set("Cookie", sessionCookie+"="+tokens[id])
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code == 200 && (!strings.Contains(w.Body.String(), "Film") || !strings.Contains(w.Header().Get("Cache-Control"), "no-store")) {
			t.Error("invalid private result")
		}
		return w.Code
	}
	if request(2) != 204 {
		t.Fatal("cross owner")
	}
	done := make(chan int, 2)
	for range 2 {
		go func() { done <- request(1) }()
	}
	a, b := <-done, <-done
	if min(a, b) != 200 || max(a, b) != 204 || request(1) != 204 {
		t.Fatal(a, b)
	}
}
