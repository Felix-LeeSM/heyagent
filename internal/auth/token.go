package auth

import (
	"crypto/sha256"
	"encoding/base64"
	"time"
)

const SessionLifetime = 30 * 24 * time.Hour
const Origin = "https://heyagent.makana.cc"

func Digest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func Valid(token string) bool {
	data, err := base64.RawURLEncoding.Strict().DecodeString(token)
	return err == nil && len(data) == 32 && len(token) == 43
}

type Account struct {
	ID    int64 `json:"id"`
	Admin bool  `json:"admin"`
}

func (a Account) Allows(admin bool) bool { return a.ID > 0 && (!admin || a.Admin) }
