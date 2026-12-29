package world

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"unicode"
)

var htmlTagPattern = regexp.MustCompile(`<[^>]*>`)

// ValidWorkCategory reports whether category is one of the supported public catalog media types.
func ValidWorkCategory(category string) bool {
	switch category {
	case "film", "book", "music", "event":
		return true
	default:
		return false
	}
}

func ValidWorkSource(source string) bool {
	switch source {
	case "ai", "seed", "tmdb", "books", "itunes", "web":
		return true
	default:
		return false
	}
}

// SanitizeWorkQuery strips control characters and HTML tags, collapses whitespace, and caps rune length.
func SanitizeWorkQuery(s string, maxRunes int) string {
	s = htmlTagPattern.ReplaceAllString(s, " ")
	var b strings.Builder
	space := false
	for _, r := range s {
		if r == 0 || unicode.IsControl(r) {
			if !space {
				b.WriteByte(' ')
				space = true
			}
			continue
		}
		if unicode.IsSpace(r) {
			if !space {
				b.WriteByte(' ')
				space = true
			}
			continue
		}
		b.WriteRune(r)
		space = false
	}
	cleaned := strings.TrimSpace(b.String())
	if maxRunes <= 0 {
		return cleaned
	}
	return TruncateRunes(cleaned, maxRunes)
}

// TruncateRunes caps s to maxRunes Unicode code points without splitting multi-byte characters.
func TruncateRunes(s string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return strings.TrimSpace(string(runes[:maxRunes-1])) + "…"
}

// NormalizeWorkID produces a deterministic, collision-resistant catalog key prefixed with category.
func NormalizeWorkID(category, title string) string {
	cat := strings.ToLower(strings.TrimSpace(category))
	if !ValidWorkCategory(cat) {
		cat = "other"
	}
	cleaned := strings.ToLower(SanitizeWorkQuery(title, 120))
	var slug strings.Builder
	dash := false
	needsHash := false
	for _, r := range cleaned {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			slug.WriteRune(r)
			dash = false
		case r == ' ' || r == '_' || r == '-' || r == '(' || r == ')' || r == ':':
			if !dash && slug.Len() > 0 {
				slug.WriteByte('_')
				dash = true
			}
		default:
			needsHash = true
			if !dash && slug.Len() > 0 {
				slug.WriteByte('_')
				dash = true
			}
		}
	}
	base := strings.Trim(slug.String(), "_")
	if len(base) > 36 {
		base = strings.TrimRight(base[:36], "_")
		needsHash = true
	}
	sum := sha256.Sum256([]byte(cat + "\x00" + cleaned))
	shortHash := hex.EncodeToString(sum[:4])
	if base == "" || needsHash {
		if base == "" {
			return cat + "_" + shortHash
		}
		return cat + "_" + base + "_" + shortHash
	}
	return cat + "_" + base
}
