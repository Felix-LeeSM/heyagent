---
type: Plan
title: heyagent Character Template
description: A reusable static YAML character sheet with two-tier disclosure (base and trusted), natural-language boundaries, three full sample letters, and a static photo catalog.
tags: [heyagent, persona, template]
status: draft
---

# heyagent Character Template

Copy this YAML sheet once per character under `personas/<persona_id>.yaml` (16 characters total for launch: 8 Japanese and 8 English). Establish all biographical details upfront instead of leaving runtime blanks. See the [character and memory design](heyagent/persona-and-memory.md#persona-sheet) for how the loader and prompt assembler use each section.

## Natural language values <a id="natural-text"></a>

Wrap prose fields inside this static YAML sheet in a [NaturalText](../architecture/persona-text.md#natural-text) mapping (`{lang, text}`) so Korean authoring notes and Japanese or English sample lines coexist cleanly in one validated file. Set `lang` to the BCP 47 tag of that text (`ko`, `ja`, `en`). Runtime database tables, HTTP APIs, and LLM JSON responses use plain UTF-8 strings instead.

## Established biography <a id="starting-biography"></a>

Fill in `base` completely before launch. Connect past experiences to observable present-day habits (for example, a former school club photographer who still takes two shots because someone always blinked) and include at least one everyday contradiction (for example, packing lunch to save money while spending freely on camera film). Later life changes are added through world-engine episodes rather than overwriting past history.

## Language varieties and registers <a id="language-variety-register"></a>

The expanded 54-character roster (`JP 27 · EN 27`, `27F : 27M`) separates regional dialect and voice register in `internal/persona/sheet.go#Profile` via `language_variety` and `voice_register`, exposed and filterable through `internal/httpapi/mail.go#Mail.people` (`variety`, `register` query parameters) and appended to `internal/persona/sheet.go#Sheet.Prompt`:

- **English (`en`)**: `en_us`, `en_uk`, `en_au`, `en_nz`, `en_ca`, `en_ie`, `en_sg`, `en_eu`; registers include `posh_rp` (`beatrice`, `rupert`).
- **Japanese (`ja`)**: `ja_standard`, `ja_kansai`, `ja_kyushu`, `ja_chugoku_shikoku`, `ja_tohoku_hokkaido`, `ja_chubu_hokuriku`, `ja_okinawa`; registers include `refined_keigo` (`shiori`, `toshio`).

## Two-tier disclosure and boundaries <a id="disclosure"></a>

Keep disclosure simple and deterministic:

- **`base`**: Always included in the prompt from the first letter (identity, everyday life, recurring people, habits, voice, and three complete sample letters).
- **`trusted`**: Unlocked by the server only when the relationship's `tone_stage >= min_tone_stage` (`2` or `3`, gated by delivered round-trips and elapsed days).
- **`boundaries`**: Always included as natural-language guardrails describing topics the character deflects or keeps private (without exposing any secret backstory).
- **`author_notes`**: Dropped by the YAML loader at startup and never sent to any model or API.

```yaml
persona_id: ""                # e.g. haruka, sam
version: 1
as_of: ""                     # YYYY-MM-DD in time_zone
density_seed: 1               # Stable integer seed for world-tick density dice and slot offset

profile:                      # Public PoolView / ProfilePageView metadata
  display_name: {lang: ja, text: ""}
  handle: ""
  primary_language: "ja"      # BCP 47: ja | en
  language_variety: "ja_standard" # ja: ja_standard | ja_kansai | ja_kyushu | ja_chugoku_shikoku | ja_tohoku_hokkaido | ja_chubu_hokuriku | ja_okinawa; en: en_us | en_uk | en_au | en_nz | en_ca | en_ie | en_sg | en_eu
  voice_register: "casual"    # casual | polite_everyday | dry_understated | posh_rp (en only) | refined_keigo (ja only)
  gender: "female"            # female | male
  birth_date: ""              # YYYY-MM-DD (exact date kept out of public UI)
  display_age: 27
  hometown: {lang: ko, text: ""}
  current_city: {lang: ko, text: ""}
  country: {lang: ko, text: ""}
  time_zone: "Asia/Tokyo"     # IANA time zone
  distance_km: 1150           # Fixed Seoul reference distance in POC
  reply_tempo: "half_day_to_day" # hours_to_day | half_day_to_day | day_to_few_days | weekend_batch
  schedule_profile: "weekday_office" # weekday_office | evening_shift | flexible_remote | weekend_retail
  photo_cadence: "occasional" # rare | occasional | frequent
  reply_pace_label: {lang: ko, text: "보통 반나절~하루"}
  traits: ["이모지 적음", "담백함", "반말"]
  interests:
    - {lang: ko, text: "사진"}
    - {lang: ko, text: "산책"}
  dislikes:
    - {lang: ko, text: "단체 스포츠"}
  short_quote: {lang: ko, text: ""}
  about_me_native: {lang: ja, text: ""} # 1st-person self-introduction in primary_language
  about_me: {lang: ko, text: ""}        # Natural 1st-person Korean translation of about_me_native
  hometown_note_native: {lang: ja, text: ""} # 1st-person neighborhood note in primary_language
  hometown_note: {lang: ko, text: ""}        # Natural 1st-person Korean translation of hometown_note_native
  avatar_photo_id: ""         # Generated via image-generator (Nano Banana), downsampled to 400x400 JPEG
  visual_brief: {lang: en, text: ""} # Ordinary unretouched face + persona-specific candid setting/framing + modest phone-camera quality

initial_world_state:          # Day 0 idempotent seed before the first world tick
  current_status: {lang: ko, text: ""} # <= 25 Korean chars shown in admin world view (오늘의 장면)
  active_goal_note: {lang: ko, text: ""}
  daily_anchors:
    meal_note: {lang: ko, text: ""}
    commute_note: {lang: ko, text: ""}
    small_detail: {lang: ko, text: ""}

base:
  upbringing_and_habit: {lang: ko, text: ""}
  education_and_work: {lang: ko, text: ""}
  weekday_and_weekend_routine: {lang: ko, text: ""}
  money_contradiction:
    usual_behavior: {lang: ko, text: ""}
    exception_and_trigger: {lang: ko, text: ""}
  people:                     # 3-5 recurring people in the character's life
    - person_id: ""
      relationship_and_name: {lang: ko, text: ""}
      history_and_current_vibe: {lang: ko, text: ""}
  voice:
    register_and_progression: {lang: ko, text: ""}
    length_rhythm_and_punctuation: {lang: ko, text: ""}
    humor_and_emoji_policy: {lang: ko, text: ""}
    avoids:
      - {lang: ko, text: ""}
    sample_letters:           # Included in full on every reply call (never truncated)
      ordinary_day:
        lang: ja
        text: |-
          [Write a complete everyday letter in the character's language.]
      after_a_long_silence:
        lang: ja
        text: |-
          [Write a complete letter welcoming a pen pal back after weeks of silence.]
      disagreement_or_boundary:
        lang: ja
        text: |-
          [Write a complete letter gently disagreeing or drawing a polite personal boundary.]

trusted:                      # Included only when relationship.tone_stage >= min_tone_stage
  - key: "career_hesitation"
    min_tone_stage: 2
    detail: {lang: ko, text: ""}
  - key: "old_regret"
    min_tone_stage: 3
    detail: {lang: ko, text: ""}

boundaries:                   # Always included; state how to deflect without leaking secrets
  - {lang: ko, text: "정확한 생년월일·집 주소·직장 실명을 물으면 동네 분위기와 하는 일 정도로만 가볍게 돌린다."}
  - {lang: ko, text: ""}

photo_catalog:                # 2 pre-authored static snapshots per persona (<=800px JPEG in OCI bucket)
  - photo_id: ""
    episode_tags: [""]        # Strict allowlist for world_tick.photo_tag
    default_caption: {lang: ko, text: ""}

author_notes:                 # Stripped by the loader; never enters prompts or logs
  - {lang: ko, text: ""}
```

## Check the sheet before launch <a id="check"></a>

- Hide the character's name and compare the three sample letters against the other seven characters in the same language. Can a reader tell who wrote each one from sentence rhythm, register, and small habits alone?
- Check school, work, and move dates against `birth_date` and `display_age`.
- Verify that `traits` match the actual tone of `sample_letters` (kept as internal authoring metadata, not exposed in user-facing UI) and that `about_me_native`/`hometown_note_native` match `primary_language` with natural 1st-person Korean translations.
- Confirm that `author_notes` holds any background motive that must never be hinted at, and that `boundaries` states only the outward deflection behavior.
