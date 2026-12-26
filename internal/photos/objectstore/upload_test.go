package objectstore

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
	"github.com/jackc/pgx/v5"
)

func TestUpload(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	var deletes atomic.Int32
	var fail, retry atomic.Bool
	var mu sync.Mutex
	var active []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		key := strings.TrimPrefix(r.URL.Path, "/"+bucket+"/")
		switch r.Method {
		case "PUT":
			if len(active) < 2 {
				active = append(active, key)
			}
			if fail.Load() && strings.HasSuffix(r.URL.Path, "thumb.jpg") {
				w.WriteHeader(500)
				return
			}
		case "DELETE":
			if key == active[0] || key == active[1] {
				t.Error("active object deleted")
			}
			if !retry.Swap(true) {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			deletes.Add(1)
			w.WriteHeader(204)
		case "GET":
			_, _ = fmt.Fprintf(w, `<ListBucketResult><Contents><Key>%s</Key><LastModified>2020-01-01T00:00:00Z</LastModified></Contents><Contents><Key>%s</Key><LastModified>2020-01-01T00:00:00Z</LastModified></Contents><IsTruncated>false</IsTruncated><Contents><Key>users/late</Key><LastModified>2020-01-01T00:00:00Z</LastModified></Contents></ListBucketResult>`, active[0], active[1])
		}
	}))
	defer srv.Close()
	b := connect(srv.URL, "synthetic", "synthetic")
	exec := func(sql string) {
		if _, err := p.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO users(id) VALUES(1);
 INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
 INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at) VALUES(1,1,1,'user','[]','',now())`)
	img := photos.Images{Full: []byte("full"), Thumbnail: []byte("thumb"), Width: 1, Height: 1}
	attach := func(u Upload) error {
		return pgx.BeginFunc(ctx, p, func(tx pgx.Tx) error { return u.Attach(ctx, tx, 1) })
	}
	good, err := b.Upload(ctx, p, img)
	if err != nil || attach(good) != nil || attach(good) == nil {
		t.Fatal("attach once")
	}
	var full, thumb string
	if err = p.QueryRow(ctx, "SELECT object_key,thumb_object_key FROM letter_photos WHERE letter_id=1").Scan(&full, &thumb); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	matches := len(active) == 2 && full == active[0] && thumb == active[1]
	mu.Unlock()
	if !matches {
		t.Fatal("missing uploaded pair")
	}
	expired, err := b.Upload(ctx, p, img)
	if err != nil {
		t.Fatal(err)
	}
	fail.Store(true)
	if _, err = b.Upload(ctx, p, img); err == nil {
		t.Fatal("expected partial PUT")
	}
	if found, err := b.CleanOne(ctx, p); err != nil || found {
		t.Fatal("early cleanup")
	}
	exec("UPDATE object_deletions SET expires_at=now(),next_attempt_at=now()")
	if attach(expired) == nil {
		t.Fatal("expired attach")
	}
	if err = b.Reconcile(ctx, p, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if found, e := b.CleanOne(ctx, p); !found || e == nil {
		t.Fatal("expected failed deletion")
	}
	var postponed bool
	if err = p.QueryRow(ctx, "SELECT count(*)=1 FROM object_deletions WHERE retry_count=1 AND next_attempt_at>now()").Scan(&postponed); err != nil || !postponed {
		t.Fatal("retry missing", err)
	}
	exec("UPDATE object_deletions SET next_attempt_at=now() WHERE retry_count=1")
	for range 5 {
		if found, err := b.CleanOne(ctx, p); err != nil || !found {
			t.Fatal("orphan", err)
		}
	}
	if found, err := b.CleanOne(ctx, p); err != nil || found || deletes.Load() != 5 {
		t.Fatal("unexpected deletion")
	}
	p.Close()
	if _, err = b.CleanOne(ctx, p); err == nil || deletes.Load() != 5 {
		t.Fatal("uncertain state")
	}
}
