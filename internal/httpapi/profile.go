package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	"github.com/jackc/pgx/v5"
)

type Profile struct {
	Name      string   `json:"display_name"`
	Handle    string   `json:"handle"`
	City      string   `json:"city"`
	Bio       string   `json:"bio"`
	Interests []string `json:"interests"`
	Japanese  int      `json:"japanese_level"`
	English   int      `json:"english_level"`
}

var handlePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{1,32}$`)

func (p Profile) Valid() bool {
	if p.Japanese < 1 || p.Japanese > 3 || p.English < 1 || p.English > 3 || !handlePattern.MatchString(p.Handle) || len(p.Interests) > 20 {
		return false
	}
	if strings.TrimSpace(p.Name) == "" || utf8.RuneCountInString(p.Name) > 64 || utf8.RuneCountInString(p.City) > 100 || utf8.RuneCountInString(p.Bio) > 1000 || strings.ContainsRune(p.Name+p.City+p.Bio, 0) {
		return false
	}
	for _, v := range p.Interests {
		if strings.TrimSpace(v) == "" || utf8.RuneCountInString(v) > 40 || strings.ContainsRune(v, 0) {
			return false
		}
	}
	return true
}

func (a API) profile(w http.ResponseWriter, r *http.Request, user auth.Account) {
	ctx := r.Context()
	var p Profile
	if r.Method == http.MethodPut {
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		dec.DisallowUnknownFields()
		if dec.Decode(&p) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) || !p.Valid() {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if p.Interests == nil {
			p.Interests = []string{}
		}
		_, err := a.Accounts.Pool.Exec(ctx, `INSERT INTO user_profiles(user_id,display_name,handle,city,bio,interests,japanese_level,english_level)
 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
 ON CONFLICT (user_id) DO UPDATE SET
 display_name=excluded.display_name,handle=excluded.handle,city=excluded.city,bio=excluded.bio,
 interests=excluded.interests,japanese_level=excluded.japanese_level,english_level=excluded.english_level`,
			user.ID, p.Name, p.Handle, p.City, p.Bio, p.Interests, p.Japanese, p.English)
		if err != nil {
			w.WriteHeader(http.StatusConflict)
			return
		}
	} else {
		err := a.Accounts.Pool.QueryRow(ctx, `SELECT display_name,handle,coalesce(city,''),coalesce(bio,''),interests,japanese_level,english_level
 FROM user_profiles WHERE user_id=$1`, user.ID).Scan(&p.Name, &p.Handle, &p.City, &p.Bio, &p.Interests, &p.Japanese, &p.English)
		if errors.Is(err, pgx.ErrNoRows) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
	}
	respond(w, p)
}
