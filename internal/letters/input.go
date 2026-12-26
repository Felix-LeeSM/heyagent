package letters

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Input struct {
	Text   string
	Photos int
}

func (l Input) Valid() bool {
	return l.Photos >= 0 && l.Photos <= 2 && (l.Photos > 0 || strings.TrimSpace(l.Text) != "") && utf8.ValidString(l.Text) && !strings.ContainsRune(l.Text, 0) && utf8.RuneCountInString(l.Text) <= 2000
}

// Prefix consumes letters in ascending thread sequence.
func Prefix(pending []Input) int {
	chars, photos := 0, 0
	for i, l := range pending {
		chars += utf8.RuneCountInString(l.Text)
		photos += l.Photos
		if !l.Valid() || chars > 6000 || photos > 4 {
			return i
		}
	}
	return len(pending)
}

type Paragraphs [][]string

func (p Paragraphs) At(paragraph, sentence int) string {
	if paragraph < 1 || paragraph > len(p) || sentence < 1 || sentence > len(p[paragraph-1]) {
		return ""
	}
	return p[paragraph-1][sentence-1]
}

func Split(text string) Paragraphs {
	result := Paragraphs{}
	var paragraph []string
	flush := func() {
		if len(paragraph) > 0 {
			result = append(result, paragraph)
			paragraph = nil
		}
	}
	for line := range strings.SplitSeq(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			flush()
			continue
		}
		chars := []rune(line)
		start := 0
		for i, c := range chars {
			last := i+1 == len(chars)
			if !last {
				next := chars[i+1]
				closes := strings.ContainsRune("。！？!?」”’", next)
				end := strings.ContainsRune("。！？!?", c) || c == '.' && unicode.IsSpace(next)
				if i > 0 && strings.ContainsRune("」”’", c) && strings.ContainsRune("。！？!? .", chars[i-1]) {
					end = true
				}
				if closes || !end {
					continue
				}
			}
			sentence := strings.TrimSpace(string(chars[start : i+1]))
			if sentence != "" {
				paragraph = append(paragraph, sentence)
			}
			start = i + 1
		}
	}
	flush()
	return result
}

type Window struct {
	History, Episodes, Moments, Letters int
}

var ErrOverflow = errors.New("E_CONTEXT_OVERFLOW")

// Count the complete rendered input, keeping optional suffixes and a letter prefix.
func Fit(w Window, read bool, count func(Window) int) (Window, error) {
	if min(w.History, w.Episodes, w.Moments) < 0 || w.Letters < 1 || count == nil {
		return Window{}, ErrOverflow
	}
	w.History = min(8, w.History)
	for {
		cost := count(w)
		if cost < 0 {
			return Window{}, ErrOverflow
		}
		if cost <= 12000 {
			return w, nil
		}
		switch {
		case w.History > 0:
			w.History--
		case w.Episodes > 0:
			w.Episodes--
		case w.Moments > 0:
			w.Moments--
		case !read && w.Letters > 1:
			w.Letters--
		default:
			return Window{}, ErrOverflow
		}
	}
}

func WorldFits(tokens int) bool { return tokens >= 0 && tokens <= 4000 }
