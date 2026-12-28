package persona

import (
	"bytes"
	"errors"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

type LanguageTag string

type NaturalText struct {
	Lang LanguageTag `yaml:"lang" json:"lang"`
	Text string      `yaml:"text" json:"text"`
}

type Contradiction struct {
	UsualBehavior       NaturalText `yaml:"usual_behavior"`
	ExceptionAndTrigger NaturalText `yaml:"exception_and_trigger"`
}

type TrustedFact struct {
	Key          string      `yaml:"key"`
	MinToneStage int         `yaml:"min_tone_stage"`
	Detail       NaturalText `yaml:"detail"`
}

type SampleLetters struct {
	OrdinaryDay            NaturalText `yaml:"ordinary_day"`
	AfterALongSilence      NaturalText `yaml:"after_a_long_silence"`
	DisagreementOrBoundary NaturalText `yaml:"disagreement_or_boundary"`
}

type DailyAnchors struct {
	MealNote    NaturalText `yaml:"meal_note"`
	CommuteNote NaturalText `yaml:"commute_note"`
	SmallDetail NaturalText `yaml:"small_detail"`
}

type InitialWorldState struct {
	CurrentStatus  NaturalText  `yaml:"current_status"`
	ActiveGoalNote NaturalText  `yaml:"active_goal_note"`
	DailyAnchors   DailyAnchors `yaml:"daily_anchors"`
}
type Profile struct {
	DisplayName        NaturalText   `yaml:"display_name"`
	Handle             string        `yaml:"handle"`
	PrimaryLanguage    string        `yaml:"primary_language"`
	LanguageVariety    string        `yaml:"language_variety"`
	VoiceRegister      string        `yaml:"voice_register"`
	Gender             string        `yaml:"gender"`
	BirthDate          string        `yaml:"birth_date"`
	DisplayAge         int           `yaml:"display_age"`
	Hometown           NaturalText   `yaml:"hometown"`
	CurrentCity        NaturalText   `yaml:"current_city"`
	Country            NaturalText   `yaml:"country"`
	TimeZone           string        `yaml:"time_zone"`
	DistanceKm         int           `yaml:"distance_km"`
	ReplyTempo         string        `yaml:"reply_tempo"`
	ScheduleProfile    string        `yaml:"schedule_profile"`
	PhotoCadence       string        `yaml:"photo_cadence"`
	ReplyPaceLabel     NaturalText   `yaml:"reply_pace_label"`
	Traits             []string      `yaml:"traits"`
	Interests          []NaturalText `yaml:"interests"`
	Dislikes           []NaturalText `yaml:"dislikes"`
	ShortQuote         NaturalText   `yaml:"short_quote"`
	AboutMeNative      NaturalText   `yaml:"about_me_native"`
	AboutMe            NaturalText   `yaml:"about_me"`
	HometownNoteNative NaturalText   `yaml:"hometown_note_native"`
	HometownNote       NaturalText   `yaml:"hometown_note"`
	AvatarPhotoID      string        `yaml:"avatar_photo_id"`
	VisualBrief        NaturalText   `yaml:"visual_brief"`
}
type Photo struct {
	PhotoID        string      `yaml:"photo_id"`
	EpisodeTags    []string    `yaml:"episode_tags"`
	DefaultCaption NaturalText `yaml:"default_caption"`
}
type Person struct {
	PersonID              string      `yaml:"person_id"`
	RelationshipAndName   NaturalText `yaml:"relationship_and_name"`
	HistoryAndCurrentVibe NaturalText `yaml:"history_and_current_vibe"`
}
type Voice struct {
	RegisterAndProgression     NaturalText   `yaml:"register_and_progression"`
	LengthRhythmAndPunctuation NaturalText   `yaml:"length_rhythm_and_punctuation"`
	HumorAndEmojiPolicy        NaturalText   `yaml:"humor_and_emoji_policy"`
	Avoids                     []NaturalText `yaml:"avoids"`
	SampleLetters              SampleLetters `yaml:"sample_letters"`
}
type Biography struct {
	UpbringingAndHabit       NaturalText   `yaml:"upbringing_and_habit"`
	EducationAndWork         NaturalText   `yaml:"education_and_work"`
	WeekdayAndWeekendRoutine NaturalText   `yaml:"weekday_and_weekend_routine"`
	MoneyContradiction       Contradiction `yaml:"money_contradiction"`
	People                   []Person      `yaml:"people"`
	Voice                    Voice         `yaml:"voice"`
}
type Sheet struct {
	PersonaID         string            `yaml:"persona_id"`
	Version           int               `yaml:"version"`
	AsOf              string            `yaml:"as_of"`
	DensitySeed       int               `yaml:"density_seed"`
	Profile           Profile           `yaml:"profile"`
	InitialWorldState InitialWorldState `yaml:"initial_world_state"`
	Base              Biography         `yaml:"base"`
	Boundaries        []NaturalText     `yaml:"boundaries"`
	PhotoCatalog      []Photo           `yaml:"photo_catalog"`
	trusted           []TrustedFact
}

var errInvalid = errors.New("invalid character sheet")
var identifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

func (n *NaturalText) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode || len(node.Content) != 4 {
		return errInvalid
	}
	for _, v := range node.Content {
		if v.ShortTag() != "!!str" {
			return errInvalid
		}
	}
	type plain NaturalText
	if node.Decode((*plain)(n)) != nil || !slices.Contains([]LanguageTag{"en", "ko", "ja"}, n.Lang) || strings.TrimSpace(n.Text) == "" {
		return errInvalid
	}
	return nil
}

func validTypes(n *yaml.Node) bool {
	if n.Kind == yaml.AliasNode {
		return false
	}
	if n.Kind == yaml.ScalarNode {
		switch n.ShortTag() {
		case "!!str", "!!int", "!!timestamp":
			return true
		}
		return false
	}
	for i, child := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 {
			key, value := child.Value, n.Content[i+1]
			switch key {
			case "version", "density_seed", "distance_km", "display_age", "min_tone_stage":
				if value.ShortTag() != "!!int" {
					return false
				}
			default:
				if value.ShortTag() == "!!int" {
					return false
				}
			}
		}
		if !validTypes(child) {
			return false
		}
	}
	return true
}

func Load(data []byte) (Sheet, error) {
	var root yaml.Node
	if yaml.Unmarshal(data, &root) != nil || !validTypes(&root) {
		return Sheet{}, errInvalid
	}
	var doc struct {
		Sheet   `yaml:",inline"`
		Trusted []TrustedFact `yaml:"trusted"`
		Notes   []NaturalText `yaml:"author_notes"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if dec.Decode(&doc) != nil || !errors.Is(dec.Decode(new(any)), io.EOF) {
		return Sheet{}, errInvalid
	}
	s := doc.Sheet
	s.trusted = doc.Trusted
	if !s.valid() {
		return Sheet{}, errInvalid
	}
	var publicText []string
	var collect func(*yaml.Node)
	collect = func(node *yaml.Node) {
		if node.Kind == yaml.ScalarNode {
			publicText = append(publicText, node.Value)
		}
		for i, child := range node.Content {
			if node.Kind == yaml.MappingNode && i%2 == 0 {
				continue
			}
			collect(child)
		}
	}
	fields := root.Content[0].Content
	for i := 0; i < len(fields); i += 2 {
		if fields[i].Value != "trusted" && fields[i].Value != "author_notes" {
			collect(fields[i+1])
		}
	}
	public := strings.Join(publicText, "\n")
	for _, note := range doc.Notes {
		if strings.Contains(public, note.Text) || strings.Contains(s.Prompt(3), note.Text) {
			return Sheet{}, errInvalid
		}
	}
	for _, fact := range s.trusted {
		if strings.Contains(public, fact.Detail.Text) || strings.Contains(s.Prompt(fact.MinToneStage-1), fact.Detail.Text) {
			return Sheet{}, errInvalid
		}
	}
	return s, nil
}

func complete(values ...NaturalText) bool {
	for _, v := range values {
		if v.Text == "" {
			return false
		}
	}
	return len(values) > 0
}

func distinct(ids []string) bool {
	seen := map[string]bool{}
	for _, id := range ids {
		if !identifier.MatchString(id) || seen[id] {
			return false
		}
		seen[id] = true
	}
	return len(ids) > 0
}

func (s Sheet) valid() bool {
	p, b, w := s.Profile, s.Base, s.InitialWorldState
	asOf, e := time.Parse(time.DateOnly, s.AsOf)
	birth, err := time.Parse(time.DateOnly, p.BirthDate)
	if e != nil || err != nil || !birth.Before(asOf) || p.DisplayAge <= 0 || p.DistanceKm <= 0 || s.Version < 1 || s.DensitySeed <= 0 || !identifier.MatchString(s.PersonaID) || !identifier.MatchString(strings.TrimPrefix(p.Handle, "@")) {
		return false
	}
	if !strings.Contains(p.TimeZone, "/") {
		return false
	}
	if _, err := time.LoadLocation(p.TimeZone); err != nil {
		return false
	}
	if !slices.Contains([]string{"ja", "en"}, p.PrimaryLanguage) || !slices.Contains([]string{"female", "male"}, p.Gender) ||
		!slices.Contains([]string{"hours_to_day", "half_day_to_day", "day_to_few_days", "weekend_batch"}, p.ReplyTempo) ||
		!slices.Contains([]string{"weekday_office", "evening_shift", "flexible_remote", "weekend_retail"}, p.ScheduleProfile) ||
		!slices.Contains([]string{"rare", "occasional", "frequent"}, p.PhotoCadence) || len(p.Traits) == 0 {
		return false
	}
	if !validVarietyAndRegister(p.PrimaryLanguage, p.LanguageVariety, p.VoiceRegister) {
		return false
	}
	for _, trait := range p.Traits {
		if !slices.Contains([]string{"이모지 적음", "담백함", "장난기", "플러팅 가능", "답장 며칠", "반말"}, trait) {
			return false
		}
	}
	v, a := b.Voice, w.DailyAnchors
	if !complete(p.DisplayName, p.Hometown, p.CurrentCity, p.Country, p.ReplyPaceLabel, p.ShortQuote, p.AboutMeNative, p.AboutMe, p.HometownNoteNative, p.HometownNote, p.VisualBrief,
		w.CurrentStatus, w.ActiveGoalNote, a.MealNote, a.CommuteNote, a.SmallDetail, b.UpbringingAndHabit, b.EducationAndWork, b.WeekdayAndWeekendRoutine,
		b.MoneyContradiction.UsualBehavior, b.MoneyContradiction.ExceptionAndTrigger, v.RegisterAndProgression, v.LengthRhythmAndPunctuation, v.HumorAndEmojiPolicy) ||
		!complete(p.Interests...) || !complete(p.Dislikes...) || !complete(v.Avoids...) || !complete(s.Boundaries...) || w.CurrentStatus.Lang != "ko" || utf8.RuneCountInString(w.CurrentStatus.Text) > 25 ||
		string(p.AboutMeNative.Lang) != p.PrimaryLanguage || string(p.HometownNoteNative.Lang) != p.PrimaryLanguage {
		return false
	}
	l := v.SampleLetters
	for _, letter := range []NaturalText{l.OrdinaryDay, l.AfterALongSilence, l.DisagreementOrBoundary} {
		if string(letter.Lang) != p.PrimaryLanguage || letter.Text == "" {
			return false
		}
	}
	if len(b.People) < 3 || len(b.People) > 5 || len(s.PhotoCatalog) != 2 {
		return false
	}
	var people, keys []string
	for _, person := range b.People {
		if !complete(person.RelationshipAndName, person.HistoryAndCurrentVibe) {
			return false
		}
		people = append(people, person.PersonID)
	}
	photos := []string{p.AvatarPhotoID}
	for _, photo := range s.PhotoCatalog {
		if !complete(photo.DefaultCaption) || !distinct(photo.EpisodeTags) {
			return false
		}
		photos = append(photos, photo.PhotoID)
	}
	for _, f := range s.trusted {
		if !complete(f.Detail) || f.MinToneStage < 2 || f.MinToneStage > 3 {
			return false
		}
		keys = append(keys, f.Key)
	}
	return distinct(people) && distinct(photos) && distinct(keys)
}

func validVarietyAndRegister(lang, variety, register string) bool {
	if variety != "" {
		switch lang {
		case "en":
			if !slices.Contains([]string{"en_us", "en_uk", "en_au", "en_nz", "en_ca", "en_ie", "en_sg", "en_eu"}, variety) {
				return false
			}
		case "ja":
			if !slices.Contains([]string{"ja_standard", "ja_kansai", "ja_kyushu", "ja_chugoku_shikoku", "ja_tohoku_hokkaido", "ja_chubu_hokuriku", "ja_okinawa"}, variety) {
				return false
			}
		default:
			return false
		}
	}
	if register != "" {
		if !slices.Contains([]string{"casual", "polite_everyday", "dry_understated", "posh_rp", "refined_keigo"}, register) {
			return false
		}
		if register == "posh_rp" && lang != "en" || register == "refined_keigo" && lang != "ja" {
			return false
		}
	}
	return true
}

func (s Sheet) WorldPrompt() string {
	p, b := s.Profile, s.Base
	m := b.MoneyContradiction
	var lines []string
	add := func(label string, items ...NaturalText) {
		for _, item := range items {
			lines = append(lines, label+" — "+item.Text)
		}
	}
	add("이름", p.DisplayName)
	add("고향", p.Hometown)
	add("거주", p.Country, p.CurrentCity)
	add("관심", p.Interests...)
	add("비관심", p.Dislikes...)
	add("일상", b.UpbringingAndHabit, b.EducationAndWork, b.WeekdayAndWeekendRoutine, m.UsualBehavior, m.ExceptionAndTrigger)
	for _, person := range b.People {
		add("주변 인물", person.RelationshipAndName, person.HistoryAndCurrentVibe)
	}
	add("경계", s.Boundaries...)
	return strings.Join(lines, "\n")
}

func (s Sheet) TrustedFacts() []TrustedFact {
	out := make([]TrustedFact, len(s.trusted))
	copy(out, s.trusted)
	return out
}

func (s Sheet) Prompt(stage int) string {
	v := s.Base.Voice
	l := v.SampleLetters
	lines := []string{s.WorldPrompt()}
	add := func(label string, items ...NaturalText) {
		for _, item := range items {
			lines = append(lines, label+" — "+item.Text)
		}
	}
	add("짧은 인용", s.Profile.ShortQuote)
	if s.Profile.LanguageVariety != "" {
		lines = append(lines, "언어 변종 — "+s.Profile.LanguageVariety)
	}
	if s.Profile.VoiceRegister != "" {
		lines = append(lines, "말투 레지스터 — "+s.Profile.VoiceRegister)
	}
	add("문체", v.RegisterAndProgression, v.LengthRhythmAndPunctuation, v.HumorAndEmojiPolicy)
	add("금지", v.Avoids...)
	add("예시", l.OrdinaryDay, l.AfterALongSilence, l.DisagreementOrBoundary)
	text := strings.Join(lines, "\n")
	for _, fact := range s.trusted {
		if stage >= fact.MinToneStage && stage <= 3 {
			text += "\n속내 — " + fact.Detail.Text
		}
	}
	return text
}
