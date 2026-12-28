package persona

import (
	"strings"
	"testing"
)

const example = `persona_id: test
version: 1
as_of: "2026-04-02"
density_seed: 1
profile:
  display_name: {lang: en, text: Sam}
  handle: sam
  primary_language: en
  gender: male
  birth_date: "2000-01-01"
  display_age: 26
  hometown: {lang: ko, text: 리즈}
  current_city: {lang: ko, text: 런던}
  country: {lang: ko, text: 영국}
  time_zone: Europe/London
  distance_km: 8800
  reply_tempo: hours_to_day
  schedule_profile: weekday_office
  photo_cadence: occasional
  reply_pace_label: {lang: ko, text: 하루}
  traits: [담백함]
  interests: [{lang: ko, text: 사진}]
  dislikes: [{lang: ko, text: 수영}]
  short_quote: {lang: en, text: Look up}
  about_me_native: {lang: en, text: I watch birds by the river.}
  about_me: {lang: ko, text: 강가에서 새를 봅니다.}
  hometown_note_native: {lang: en, text: The path beside the weir is my favourite walk.}
  hometown_note: {lang: ko, text: 강가}
  avatar_photo_id: avatar
  visual_brief: {lang: en, text: riverside portrait}
initial_world_state:
  current_status: {lang: ko, text: 산책 중}
  active_goal_note: {lang: ko, text: 강 건너기}
  daily_anchors:
    meal_note: {lang: ko, text: 빵}
    commute_note: {lang: ko, text: 도보}
    small_detail: {lang: ko, text: 우산}
base:
  upbringing_and_habit: {lang: ko, text: 일찍 기상}
  education_and_work: {lang: ko, text: 지리 교사}
  weekday_and_weekend_routine: {lang: ko, text: 주말 산책}
  money_contradiction:
    usual_behavior: {lang: ko, text: 절약}
    exception_and_trigger: {lang: ko, text: 등산화}
  people:
    - {person_id: a, relationship_and_name: {lang: ko, text: 모}, history_and_current_vibe: {lang: ko, text: 친함}}
    - {person_id: b, relationship_and_name: {lang: ko, text: 부}, history_and_current_vibe: {lang: ko, text: 친함}}
    - {person_id: c, relationship_and_name: {lang: ko, text: 친구}, history_and_current_vibe: {lang: ko, text: 친함}}
  voice:
    register_and_progression: {lang: ko, text: 반말}
    length_rhythm_and_punctuation: {lang: ko, text: 짧게}
    humor_and_emoji_policy: {lang: ko, text: 농담}
    avoids: [{lang: ko, text: 과장}]
    sample_letters:
      ordinary_day: {lang: en, text: I saw a robin.}
      after_a_long_silence: {lang: en, text: Welcome back.}
      disagreement_or_boundary: {lang: en, text: I would rather walk.}
trusted:
  - {key: regret, min_tone_stage: 2, detail: {lang: ko, text: SECRET_TWO}}
  - {key: hope, min_tone_stage: 3, detail: {lang: ko, text: SECRET_THREE}}
boundaries: [{lang: ko, text: 주소는 비공개}]
photo_catalog:
  - {photo_id: rain, episode_tags: [weather], default_caption: {lang: ko, text: 소나기}}
  - {photo_id: river, episode_tags: [walk], default_caption: {lang: ko, text: 개울}}
author_notes: [{lang: ko, text: NEVER_SEND}]
`

func TestDisclosure(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"haruka", "ren", "kenji", "sam", "claire", "noah"} {
		raw := strings.Replace(example, "persona_id: test", "persona_id: "+id, 1)
		if id == "haruka" || id == "ren" || id == "kenji" {
			raw = strings.NewReplacer("primary_language: en", "primary_language: ja", "lang: en", "lang: ja", "I saw a robin.", "鳥を見た。", "Welcome back.", "おかえり。", "I would rather walk.", "歩きたい。").Replace(raw)
		}
		sheet, err := Load([]byte(raw))
		if err != nil {
			t.Fatal(err)
		}
		for _, stage := range []int{0, 1, 2, 3, 4} {
			prompt := sheet.Prompt(stage)
			if strings.Contains(prompt, "NEVER_SEND") || strings.Contains(prompt, "SECRET_TWO") != (stage == 2 || stage == 3) || strings.Contains(prompt, "SECRET_THREE") != (stage == 3) || !strings.Contains(prompt, "주소는 비공개") {
				t.Fatal(id, stage)
			}
		}
		if strings.Contains(sheet.WorldPrompt(), "SECRET") || strings.Contains(sheet.WorldPrompt(), "NEVER_SEND") {
			t.Fatal(id)
		}
	}
}

func TestInvalid(t *testing.T) {
	t.Parallel()
	for from, to := range map[string]string{"lang: en": "lang: de", "primary_language: en": "primary_language: ko", "ordinary_day:": "missing:", "lang: en, text: Welcome": "lang: ja, text: Welcome", "lang: en, text: I watch birds by the river.": "lang: ja, text: I watch birds by the river.", "lang: en, text: The path beside the weir is my favourite walk.": "lang: ja, text: The path beside the weir is my favourite walk.", "text: 개울": "text: ' '", "{lang: ko, text: 산책 중}": "산책 중", "Europe/London": "Local", "min_tone_stage: 2": "min_tone_stage: 1", "photo_id: river": "photo_id: rain", "산책 중": "SECRET_THREE", "소나기": "NEVER_SEND", "리즈": "SECRET_TWO", "주소는 비공개": "SECRET_TWO", "I saw a robin.": "NEVER_SEND", "density_seed: 1": "", "2026-04-02": "2026-02-30", "NEVER_SEND}]": "NEVER_SEND}]\n---\na: b"} {
		if _, err := Load([]byte(strings.Replace(example, from, to, 1))); err == nil {
			t.Error(from)
		}
	}
}

func TestStrictSheet(t *testing.T) {
	t.Parallel()
	for from, to := range map[string]string{"min_tone_stage: 2": "min_tone_stage: 2.9", "lang: ko, text: 산책 중": "lang: ja, text: 산책 중", "version: 1": "version: 1.9"} {
		if _, err := Load([]byte(strings.Replace(example, from, to, 1))); err == nil {
			t.Error(from)
		}
	}
	raw := strings.Replace(example, "text: I saw a robin.", `text: "I saw a robin.\nIt flew home."`, 1)
	s, err := Load([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"I saw a robin.\nIt flew home.", "Welcome back.", "I would rather walk."} {
		if strings.Contains(s.WorldPrompt(), text) {
			t.Fatalf("WorldPrompt leaked sample letter %q", text)
		}
	}
	for _, stage := range []int{1, 2, 3} {
		for _, text := range []string{"I saw a robin.\nIt flew home.", "Welcome back.", "I would rather walk."} {
			if !strings.Contains(s.Prompt(stage), text) {
				t.Fatal(stage, text)
			}
		}
	}
}

func TestLanguageVarietyAndRegister(t *testing.T) {
	t.Parallel()
	enValid := strings.Replace(example, "primary_language: en", "primary_language: en\n  language_variety: en_uk\n  voice_register: posh_rp", 1)
	s, err := Load([]byte(enValid))
	if err != nil {
		t.Fatalf("expected valid en_uk/posh_rp sheet, got %v", err)
	}
	if !strings.Contains(s.Prompt(1), "언어 변종 — en_uk") || !strings.Contains(s.Prompt(1), "말투 레지스터 — posh_rp") {
		t.Fatalf("expected variety and register in Prompt(1)")
	}
	if strings.Contains(s.WorldPrompt(), "en_uk") || strings.Contains(s.WorldPrompt(), "posh_rp") {
		t.Fatalf("WorldPrompt should not expand with register directives")
	}
	jaBase := strings.NewReplacer("primary_language: en", "primary_language: ja", "lang: en", "lang: ja", "I saw a robin.", "鳥を見た。", "Welcome back.", "おかえり。", "I would rather walk.", "歩きたい。").Replace(example)
	jaValid := strings.Replace(jaBase, "primary_language: ja", "primary_language: ja\n  language_variety: ja_kansai\n  voice_register: refined_keigo", 1)
	if _, err := Load([]byte(jaValid)); err != nil {
		t.Fatalf("expected valid ja_kansai/refined_keigo sheet, got %v", err)
	}
	for name, bad := range map[string]string{
		"unknown_variety":     strings.Replace(example, "primary_language: en", "primary_language: en\n  language_variety: en_mars", 1),
		"ja_variety_on_en":    strings.Replace(example, "primary_language: en", "primary_language: en\n  language_variety: ja_kansai", 1),
		"en_variety_on_ja":    strings.Replace(jaBase, "primary_language: ja", "primary_language: ja\n  language_variety: en_uk", 1),
		"posh_rp_on_ja":       strings.Replace(jaBase, "primary_language: ja", "primary_language: ja\n  voice_register: posh_rp", 1),
		"refined_keigo_on_en": strings.Replace(example, "primary_language: en", "primary_language: en\n  voice_register: refined_keigo", 1),
		"unknown_register":    strings.Replace(example, "primary_language: en", "primary_language: en\n  voice_register: robotic", 1),
	} {
		if _, err := Load([]byte(bad)); err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}
