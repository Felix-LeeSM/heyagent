package catalog

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExternalLookupsAndPrivacy(t *testing.T) {
	ctx := t.Context()

	var seenQueries []string
	tmdb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenQueries = append(seenQueries, r.URL.RawQuery)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]any{
				{"title": "Past Lives", "overview": "Two childhood friends reunite in New York.", "release_date": "2023-06-02"},
			},
		})
	}))
	t.Cleanup(tmdb.Close)

	gb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
	}))
	t.Cleanup(gb.Close)

	ol := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenQueries = append(seenQueries, r.URL.RawQuery)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"docs": []map[string]any{
				{"title": "Invisible Cities", "author_name": []string{"Italo Calvino"}, "first_publish_year": 1972, "first_sentence": []string{"Cities are a set of many things."}},
			},
		})
	}))
	t.Cleanup(ol.Close)

	itunes := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenQueries = append(seenQueries, r.URL.RawQuery)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]any{
				{"artistName": "Nujabes", "collectionName": "Modal Soul", "primaryGenreName": "Hip-Hop", "releaseDate": "2005-11-11T00:00:00Z"},
			},
		})
	}))
	t.Cleanup(itunes.Close)

	brave := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Subscription-Token") != "brave-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		seenQueries = append(seenQueries, r.URL.RawQuery)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"web": map[string]any{
				"results": []map[string]any{
					{"title": "Autumn Book Fair", "description": "<strong>Independent</strong> presses gather in Kyoto."},
				},
			},
		})
	}))
	t.Cleanup(brave.Close)

	// Without optional keys, film/event gracefully skip instead of failing.
	noKey := Client{TMDBBaseURL: tmdb.URL, BraveBaseURL: brave.URL}
	if _, found, err := noKey.Lookup(ctx, "Past Lives", "film", "Seoul"); err != nil || found {
		t.Fatalf("expected film skip without key: found=%v err=%v", found, err)
	}
	if _, found, err := noKey.Lookup(ctx, "Autumn Book Fair", "event", "Kyoto"); err != nil || found {
		t.Fatalf("expected event skip without key: found=%v err=%v", found, err)
	}

	c := Client{
		TMDBKey:            "v3-key",
		BraveKey:           "brave-secret",
		TMDBBaseURL:        tmdb.URL,
		GoogleBooksBaseURL: gb.URL,
		OpenLibraryBaseURL: ol.URL,
		ITunesBaseURL:      itunes.URL,
		BraveBaseURL:       brave.URL,
	}
	cases := []struct {
		title, category, city, wantSource, wantSub string
	}{
		{"Past Lives", "film", "ignored-city", "tmdb", "2023"},
		{"Invisible Cities", "book", "", "books", "Italo Calvino"},
		{"Modal Soul", "music", "", "itunes", "Nujabes"},
		{"Autumn Book Fair", "event", "Kyoto", "web", "Independent presses"},
	}
	for _, tc := range cases {
		entry, found, err := c.Lookup(ctx, tc.title, tc.category, tc.city)
		if err != nil || !found {
			t.Fatalf("%s (%s): found=%v err=%v", tc.title, tc.category, found, err)
		}
		if entry.Source != tc.wantSource || (!strings.Contains(entry.Summary, tc.wantSub) && !strings.Contains(entry.Title, tc.wantSub)) {
			t.Fatalf("%s (%s): unexpected entry %+v", tc.title, tc.category, entry)
		}
	}
	joined := strings.Join(seenQueries, "&")
	for _, forbidden := range []string{"ignored-city", "SECRET_LETTER", "user_id"} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("unexpected query leakage %q in %s", forbidden, joined)
		}
	}

	// Verify TMDB v4 Bearer header path and Google Books primary hit.
	var gotAuth string
	tmdbBearer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if r.URL.Query().Get("api_key") != "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"results": []map[string]any{{"title": "Decision to Leave", "overview": "A detective story.", "release_date": "2022-06-29"}},
		})
	}))
	t.Cleanup(tmdbBearer.Close)
	gbHit := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{
				{"volumeInfo": map[string]any{"title": "Kafka on the Shore", "authors": []string{"Haruki Murakami"}, "publishedDate": "2002-09-12", "description": "A metaphysical novel."}},
			},
		})
	}))
	t.Cleanup(gbHit.Close)
	cBearer := Client{TMDBKey: "header.payload.sig", TMDBBaseURL: tmdbBearer.URL, GoogleBooksBaseURL: gbHit.URL}
	if entry, found, err := cBearer.Lookup(ctx, "Decision to Leave", "film", ""); err != nil || !found || gotAuth != "Bearer header.payload.sig" || entry.Source != "tmdb" {
		t.Fatalf("bearer lookup failed: auth=%q entry=%+v found=%v err=%v", gotAuth, entry, found, err)
	}
	if entry, found, err := cBearer.Lookup(ctx, "Kafka on the Shore", "book", ""); err != nil || !found || entry.Title != "Kafka on the Shore" || !strings.Contains(entry.Summary, "metaphysical") {
		t.Fatalf("google books primary hit failed: entry=%+v found=%v err=%v", entry, found, err)
	}

	// Verify transport errors scrub api_key query parameters.
	deadURL := tmdb.URL
	tmdb.Close()
	if _, _, err := (Client{TMDBKey: "SUPER_SECRET_V3_KEY", TMDBBaseURL: deadURL}).Lookup(ctx, "Past Lives", "film", ""); err == nil || strings.Contains(err.Error(), "SUPER_SECRET_V3_KEY") {
		t.Fatalf("expected scrubbed error without api_key, got: %v", err)
	}
}
