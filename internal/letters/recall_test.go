package letters

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestNormalizeKeywords(t *testing.T) {
	t.Parallel()
	tooLong := strings.Repeat("a", MaxKeywordRunes+1)
	raw := []string{"  Coffee ", "TEA", "coffee", "", "bad\x00kw", tooLong, "k3", "k4", "k5", "k6", "k7"}
	got := NormalizeKeywords(raw, MaxLetterKw)
	want := []string{"coffee", "tea", "k3", "k4", "k5", "k6"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if got := NormalizeKeywords([]string{" ", "bad\x00"}, 6); got != nil {
		t.Fatalf("expected nil, got %v", got)
	}
	if got := NormalizeKeywords([]string{"ok"}, 0); got != nil {
		t.Fatalf("expected nil for zero cap, got %v", got)
	}
}

func TestParseRecallQuery(t *testing.T) {
	t.Parallel()
	q, err := ParseRecallQuery(json.RawMessage(`{
		"must_any_groups": [[" Coffee ", "latte", "COFFEE", "x4", "x5"], [" ", "bad\u0000"], ["Kyoto"], ["g3"], ["g4"], ["g5"]],
		"exclude": ["Rain", "rain", "s1", "s2", "s3", "s4", "s5"],
		"from_date": "2026-01-10",
		"to_date": "2026-03-01",
		"sender": "USER",
		"limit": 20
	}`), true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(q.MustAnyGroups) != 4 || !slices.Equal(q.MustAnyGroups[0], []string{"coffee", "latte", "x4", "x5"}) || !slices.Equal(q.MustAnyGroups[1], []string{"kyoto"}) {
		t.Fatalf("unexpected groups: %+v", q.MustAnyGroups)
	}
	if !slices.Equal(q.Exclude, []string{"rain", "s1", "s2", "s3", "s4", "s5"}) {
		t.Fatalf("unexpected exclude: %+v", q.Exclude)
	}
	if q.FromDate != "2026-01-10" || q.ToDate != "2026-03-01" || q.Sender != "user" || q.Limit != MaxRecallLimit {
		t.Fatalf("unexpected query fields: %+v", q)
	}

	def, err := ParseRecallQuery(nil, false)
	if err != nil || def.Limit != DefaultRecallLim || def.Sender != "" {
		t.Fatalf("unexpected default query: %+v err=%v", def, err)
	}
	disallowed, err := ParseRecallQuery(json.RawMessage(`{"sender":"user","limit":-2}`), false)
	if err != nil || disallowed.Sender != "" || disallowed.Limit != DefaultRecallLim {
		t.Fatalf("sender should be stripped when disallowed: %+v err=%v", disallowed, err)
	}
	unknownSender, err := ParseRecallQuery(json.RawMessage(`{"sender":"admin"}`), true)
	if err != nil || unknownSender.Sender != "" {
		t.Fatalf("unknown sender should normalize to empty: %+v err=%v", unknownSender, err)
	}

	for _, bad := range []string{
		`not-json`,
		`{"from_date":"2026-13-01"}`,
		`{"to_date":"2026-2-1"}`,
		`{"from_date":"2026-05-01","to_date":"2026-04-01"}`,
	} {
		if _, err := ParseRecallQuery(json.RawMessage(bad), true); err == nil {
			t.Fatalf("expected error for %s", bad)
		}
	}
}

func TestParseLetterIndex(t *testing.T) {
	t.Parallel()
	scope := Scope{
		Thread:   "t",
		Language: "en",
		Inputs: map[string]Source{
			"10":      {Thread: "t", Sender: "user", Seq: 1, Body: Paragraphs{{"Hello."}}},
			"11":      {Thread: "t", Sender: "user", Seq: 2, Body: Paragraphs{{"Bye."}}},
			"foreign": {Thread: "other", Sender: "user", Seq: 1, Body: Paragraphs{{"Secret."}}},
		},
	}
	longTopic := strings.Repeat("x", MaxTopicRunes+1)
	raw := `{
		"reply_paragraphs": [["Hi there."]],
		"letter_index": {
			"reply_topic": "  Kyoto autumn coffee plan  ",
			"reply_keywords": ["Kyoto", "COFFEE", "kyoto", "k3", "k4", "k5", "k6", "k7"],
			"user_letters": [
				{"letter_id": "10", "topic": "  First visit  ", "keywords": ["Travel", "KYOTO"]},
				{"letter_id": "10", "topic": "Duplicate ignored", "keywords": ["dup"]},
				{"letter_id": "foreign", "topic": "Should drop", "keywords": ["secret"]},
				{"letter_id": "missing", "topic": "Should drop", "keywords": ["none"]},
				{"letter_id": "11", "topic": "` + longTopic + `", "keywords": ["   "]}
			]
		}
	}`
	reply, err := scope.Parse([]byte(raw))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reply.Index.ReplyTopic != "Kyoto autumn coffee plan" {
		t.Fatalf("unexpected reply topic: %q", reply.Index.ReplyTopic)
	}
	if !slices.Equal(reply.Index.ReplyKeywords, []string{"kyoto", "coffee", "k3", "k4", "k5", "k6"}) {
		t.Fatalf("unexpected reply keywords: %v", reply.Index.ReplyKeywords)
	}
	if len(reply.Index.UserLetters) != 1 || reply.Index.UserLetters[0].LetterID != "10" || reply.Index.UserLetters[0].Topic != "First visit" || !slices.Equal(reply.Index.UserLetters[0].Keywords, []string{"travel", "kyoto"}) {
		t.Fatalf("unexpected user letter index: %+v", reply.Index.UserLetters)
	}
}
