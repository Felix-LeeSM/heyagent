package letters

import (
	"strings"
	"testing"
)

func TestPartial(t *testing.T) {
	t.Parallel()
	scope := Scope{Thread: "t", Language: "en", Inputs: map[string]Source{
		"in": {"t", "user", 2, Paragraphs{{"mine"}}}, "foreign": {"other", "user", 1, Paragraphs{{"secret"}}},
	}, Works: map[string]bool{"a": true, "b": true, "c": true}, Photos: map[string]bool{"allowed": true}}
	raw := `{"reply_paragraphs":[["Hello."]],"correction_note":{"target_letter_id":"in","paragraph_index":1,"sentence_index":1,"suggestion":"our","explanation":"test"},"nuance_note":123,"recommended_work_ids":["x","a","a","b","c"],"attach_photo_id":"sent","memory_patch":{"upsert_facts":[{"source_letter_id":"foreign","key":"a","value":"b"}]}}`
	for _, id := range []string{"in", "foreign", "missing"} {
		r, err := scope.Parse([]byte(strings.Replace(raw, `"in"`, `"`+id+`"`, 1)))
		if err != nil || r.Body.At(1, 1) != "Hello." || (r.Correction != nil) != (id == "in") || r.Nuance != nil || len(r.Memory.Facts) != 0 || r.Photo != "" || strings.Join(r.Works, ",") != "a,b" {
			t.Fatal(id, r, err)
		}
		if id == "in" && r.Correction.Original != "mine" {
			t.Fatal(r.Correction)
		}
	}
	for _, bad := range []string{"", "안녕하세요", "こんにちは"} {
		if _, err := scope.Parse([]byte(strings.Replace(raw, "Hello.", bad, 1))); err == nil {
			t.Error("bad body")
		}
	}
}
