package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/db/dbtest"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/photos"
)

func TestPrivateETag(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false),(2,true);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at) VALUES(1,1,1,'user','[]','',now()),(2,1,2,'persona','[]','',now());
INSERT INTO letter_photos(letter_id,source,object_key,thumb_object_key,width,height,catalog_photo_id) VALUES(1,'user_upload','full','thumb',1,1,NULL),(2,'persona_catalog','catalog','small',1,1,'a');`); err != nil {
		t.Fatal(err)
	}
	var upload, catalog string
	if err := p.QueryRow(ctx, "SELECT max(id::text) FILTER(WHERE letter_id=1),max(id::text) FILTER(WHERE letter_id=2) FROM letter_photos").Scan(&upload, &catalog); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	var calls int
	m := Media{API: API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}}, Avatars: map[string]string{"a": "avatar"}, Get: func(_ context.Context, key string) ([]byte, error) { calls++; return []byte(key), nil }}
	m.Register(mux)
	tokens := []string{"", base64.RawURLEncoding.EncodeToString(make([]byte, 32)), base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))}
	for _, id := range []int{1, 2} {
		if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,$2,now(),now()+interval '1 hour')", auth.Digest(tokens[id]), id); err != nil {
			t.Fatal(err)
		}
	}
	get := func(id int, path, etag string, code int, body string) string {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, "GET", "/api/"+path, nil)
		req.Header.Set("Cookie", sessionCookie+"="+tokens[id])
		req.Header.Set("If-None-Match", etag)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		if res.Code != code || res.Body.String() != body {
			t.Fatal(code, res.Code)
		}
		return res.Header().Get("ETag")
	}
	get(1, "photos/"+upload, "*", 403, "")
	if _, err := p.Exec(ctx, "UPDATE letters SET delivered_at=now() WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	tag := get(1, "photos/"+upload+"?size=thumb", "", 200, "thumb")
	if tag == "" {
		t.Fatal("etag")
	}
	get(1, "photos/"+upload+"?size=thumb", tag, 304, "")
	get(1, "photos/"+upload+"?size=full", tag, 200, "full")
	get(2, "photos/"+upload+"?size=thumb", tag, 403, "")
	get(1, "photos/"+catalog, "*", 403, "")
	get(0, "avatars/a", "*", 401, "")
	get(1, "avatars/a", "", 200, "avatar")
	if _, err := p.Exec(ctx, `UPDATE letters SET delivered_at=now() WHERE id=2;
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(3,1,3,'persona','[]','',now(),now());
INSERT INTO letter_photos(letter_id,source,object_key,thumb_object_key,width,height,catalog_photo_id) VALUES(3,'persona_catalog','catalog','small',1,1,'a')`); err != nil {
		t.Fatal(err)
	}
	var another string
	if err := p.QueryRow(ctx, "SELECT id::text FROM letter_photos WHERE letter_id=3").Scan(&another); err != nil || another == catalog {
		t.Fatal(err)
	}
	get(1, "photos/"+another, "", 200, "catalog")
	get(2, "photos/"+catalog, "*", 403, "")
	if calls != 4 {
		t.Fatal(calls)
	}
}

func TestPhotoCacheHeadersAndVariants(t *testing.T) {
	ctx := t.Context()
	p := dbtest.Open(t)
	if _, err := p.Exec(ctx, `INSERT INTO users(id,is_admin) VALUES(1,false);
INSERT INTO threads(id,user_id,persona_id) VALUES(1,1,'a');
INSERT INTO letters(id,thread_id,seq,sender,paragraphs,original_text,deliver_at,delivered_at) VALUES(1,1,1,'user','[]','',now(),now());
INSERT INTO letter_photos(letter_id,source,object_key,thumb_object_key,width,height,catalog_photo_id) VALUES(1,'user_upload','full','thumb',400,400,NULL);`); err != nil {
		t.Fatal(err)
	}
	var photoID string
	if err := p.QueryRow(ctx, "SELECT id::text FROM letter_photos WHERE letter_id=1").Scan(&photoID); err != nil {
		t.Fatal(err)
	}
	src := image.NewRGBA(image.Rect(0, 0, 400, 400))
	for y := range 400 {
		for x := range 400 {
			src.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 120, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatal(err)
	}
	jpegBytes := buf.Bytes()

	mux := http.NewServeMux()
	calls := 0
	m := Media{
		API:     API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}},
		Avatars: map[string]string{"a": "avatar-key"},
		Get:     func(_ context.Context, _ string) ([]byte, error) { calls++; return jpegBytes, nil },
	}
	m.Register(mux)
	tok := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	if _, err := p.Exec(ctx, "INSERT INTO sessions VALUES($1,1,now(),now()+interval '1 hour')", auth.Digest(tok)); err != nil {
		t.Fatal(err)
	}
	do := func(path string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequestWithContext(ctx, "GET", "/api/"+path, nil)
		req.Header.Set("Cookie", sessionCookie+"="+tok)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}
	sm := do("avatars/a?size=sm")
	md := do("avatars/a?size=md")
	lg := do("avatars/a?size=lg")
	bad := do("avatars/a?size=huge")
	if sm.Code != 200 || md.Code != 200 || lg.Code != 200 || bad.Code != 400 {
		t.Fatalf("unexpected codes: sm=%d md=%d lg=%d bad=%d", sm.Code, md.Code, lg.Code, bad.Code)
	}
	if sm.Header().Get("Cache-Control") != photos.AvatarCacheControl || sm.Header().Get("Vary") != "Cookie" {
		t.Fatalf("bad avatar headers: cc=%q vary=%q", sm.Header().Get("Cache-Control"), sm.Header().Get("Vary"))
	}
	if sm.Header().Get("ETag") == md.Header().Get("ETag") || md.Header().Get("ETag") == lg.Header().Get("ETag") {
		t.Fatal("variant ETags must differ")
	}
	for name, tc := range map[string]struct {
		body []byte
		want int
	}{"sm": {sm.Body.Bytes(), 96}, "md": {md.Body.Bytes(), 200}, "lg": {lg.Body.Bytes(), 400}} {
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(tc.body))
		if err != nil || cfg.Width != tc.want || cfg.Height != tc.want {
			t.Fatalf("%s size=%dx%d err=%v want=%d", name, cfg.Width, cfg.Height, err, tc.want)
		}
	}
	callsAfterFirst := calls
	if repeat := do("avatars/a?size=md"); repeat.Code != 200 || calls != callsAfterFirst {
		t.Fatalf("expected cache hit: code=%d calls=%d->%d", repeat.Code, callsAfterFirst, calls)
	}
	att := do("photos/" + photoID + "?size=sm")
	if att.Code != 200 || att.Header().Get("Cache-Control") != photos.PhotoCacheControl || att.Header().Get("Vary") != "Cookie" {
		t.Fatalf("bad attachment response: code=%d cc=%q vary=%q", att.Code, att.Header().Get("Cache-Control"), att.Header().Get("Vary"))
	}
	if do("photos/"+photoID+"?size=huge").Code != 400 {
		t.Fatal("expected 400 on invalid attachment size")
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(att.Body.Bytes()))
	if err != nil || cfg.Width != 240 || cfg.Height != 240 {
		t.Fatalf("attachment sm=%dx%d err=%v", cfg.Width, cfg.Height, err)
	}

	failMux := http.NewServeMux()
	Media{
		API:     API{Accounts: store.Store{Pool: p}, Mail: mail.Store{Pool: p}},
		Avatars: map[string]string{"a": "avatar-fail"},
		Get:     nil,
	}.Register(failMux)
	failReq := httptest.NewRequestWithContext(ctx, "GET", "/api/avatars/a?size=md", nil)
	failReq.Header.Set("Cookie", sessionCookie+"="+tok)
	failRes := httptest.NewRecorder()
	failMux.ServeHTTP(failRes, failReq)
	if failRes.Code != 503 || failRes.Header().Get("Cache-Control") != "no-store" || failRes.Header().Get("ETag") != "" {
		t.Fatalf("503 must be no-store without ETag: code=%d cc=%q etag=%q", failRes.Code, failRes.Header().Get("Cache-Control"), failRes.Header().Get("ETag"))
	}
}
