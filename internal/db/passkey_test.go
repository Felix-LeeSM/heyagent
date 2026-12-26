package db

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/Felix-LeeSM/heyagent/internal/auth/store"
	"github.com/Felix-LeeSM/heyagent/internal/httpapi"
	"github.com/fxamacker/cbor/v2"
)

func TestPasskeyRoundTrip(t *testing.T) {
	roundTrip(t, httpapi.Site{}, auth.Origin, "heyagent.makana.cc")
}
func TestLocalPasskey(t *testing.T) {
	roundTrip(t, httpapi.Site{Local: true}, "http://localhost:5173", "localhost")
}
func roundTrip(t *testing.T, site httpapi.Site, origin, rpid string) {
	t.Helper()
	p := database(t)
	ctx := t.Context()
	if err := Migrate(ctx, p); err != nil {
		t.Fatal(err)
	}
	accounts := store.Store{Pool: p}
	code := strings.Repeat("A", 43)
	if err := accounts.Bootstrap(ctx, code); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	if err := site.Register(mux, accounts); err != nil {
		t.Fatal(err)
	}
	post := func(path string, body any, c *http.Cookie, status int) *http.Response {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequestWithContext(ctx, "POST", "/api/auth/"+path, bytes.NewReader(data))
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		if c != nil {
			r.AddCookie(c)
		}
		w := httptest.NewRecorder()
		site.Protect(mux).ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s: %d", path, w.Code)
		}
		return w.Result()
	}
	key, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id := []byte{1, 2, 3, 4}
	encode := base64.RawURLEncoding.EncodeToString
	var handle string
	for _, mode := range []string{"register", "login"} {
		start := post(mode+"/start", map[string]string{"code": code}, nil, 200)
		var opts struct {
			PublicKey struct {
				Challenge string
				User      struct{ ID string }
			}
		}
		err = json.NewDecoder(start.Body).Decode(&opts)
		_ = start.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		kind := "webauthn.get"
		if mode == "register" {
			kind = "webauthn.create"
			handle = opts.PublicKey.User.ID
		}
		client, err := json.Marshal(map[string]string{"type": kind, "challenge": opts.PublicKey.Challenge, "origin": origin})
		if err != nil {
			t.Fatal(err)
		}
		rp := sha256.Sum256([]byte(rpid))
		data := append(rp[:], 5, 0, 0, 0, 1)
		response := map[string]string{"clientDataJSON": encode(client)}
		if mode == "register" {
			data[32] |= 64
			data[36] = 0
			data = append(data, make([]byte, 17)...)
			data = append(data, 4)
			data = append(data, id...)
			pub, err := cbor.Marshal(map[int]any{1: 1, 3: -8, -1: 6, -2: []byte(key)})
			if err != nil {
				t.Fatal(err)
			}
			object, err := cbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": append(data, pub...)})
			if err != nil {
				t.Fatal(err)
			}
			response["attestationObject"] = encode(object)
		} else {
			digest := sha256.Sum256(client)
			response["authenticatorData"] = encode(data)
			response["signature"] = encode(ed25519.Sign(private, append(data, digest[:]...)))
			response["userHandle"] = handle
		}
		payload := map[string]any{"id": encode(id), "rawId": encode(id), "type": "public-key", "response": response}
		finish := post("finish", payload, start.Cookies()[0], 204)
		_ = finish.Body.Close()
		var session string
		for _, c := range finish.Cookies() {
			if c.Name == "__Host-heyagent" && c.HttpOnly && c.Secure {
				session = c.Value
			}
		}
		if a, err := accounts.Session(ctx, session); err != nil || !a.Admin {
			t.Fatal("missing account")
		}
		replay := post("finish", payload, start.Cookies()[0], 401)
		_ = replay.Body.Close()
	}
}
