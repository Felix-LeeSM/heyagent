package persona

import (
	"slices"
	"strings"
)

type OverridePerson struct {
	ID           string `json:"id"`
	Relationship string `json:"relationship"`
	History      string `json:"history"`
}

type OverrideTrusted struct {
	Key          string `json:"key"`
	MinToneStage int    `json:"minToneStage"`
	Detail       string `json:"detail"`
}

type OverrideSampleLetters struct {
	OrdinaryDay            *string `json:"ordinaryDay,omitempty"`
	AfterLongSilence       *string `json:"afterLongSilence,omitempty"`
	DisagreementOrBoundary *string `json:"disagreementOrBoundary,omitempty"`
}

// OverridePatch holds editable persona fields layered on top of static YAML sheets.
// Immutable identity fields (persona_id, primary_language, avatar_photo_id, photo_catalog) are excluded.
type OverridePatch struct {
	Quote             *string                `json:"quote,omitempty"`
	AboutNative       *string                `json:"aboutNative,omitempty"`
	About             *string                `json:"about,omitempty"`
	HometownNote      *string                `json:"hometownNote,omitempty"`
	LanguageVariety   *string                `json:"languageVariety,omitempty"`
	VoiceRegister     *string                `json:"voiceRegister,omitempty"`
	Traits            *[]string              `json:"traits,omitempty"`
	ReplyTempo        *string                `json:"replyTempo,omitempty"`
	ScheduleProfile   *string                `json:"scheduleProfile,omitempty"`
	PhotoCadence      *string                `json:"photoCadence,omitempty"`
	PaceLabel         *string                `json:"paceLabel,omitempty"`
	Interests         *[]string              `json:"interests,omitempty"`
	Dislikes          *[]string              `json:"dislikes,omitempty"`
	Routine           *string                `json:"routine,omitempty"`
	MoneyUsual        *string                `json:"moneyUsual,omitempty"`
	MoneyException    *string                `json:"moneyException,omitempty"`
	People            *[]OverridePerson      `json:"people,omitempty"`
	VoiceRegisterNote *string                `json:"voiceRegisterNote,omitempty"`
	LengthRhythm      *string                `json:"lengthRhythm,omitempty"`
	Avoids            *[]string              `json:"avoids,omitempty"`
	Boundaries        *[]string              `json:"boundaries,omitempty"`
	Trusted           *[]OverrideTrusted     `json:"trusted,omitempty"`
	SampleLetters     *OverrideSampleLetters `json:"sampleLetters,omitempty"`
}

func toNaturalTexts(items []string, lang LanguageTag) ([]NaturalText, bool) {
	out := make([]NaturalText, 0, len(items))
	for _, raw := range items {
		t := strings.TrimSpace(raw)
		if t == "" {
			continue
		}
		out = append(out, NaturalText{Lang: lang, Text: t})
	}
	return out, len(out) > 0
}

func (s Sheet) ApplyOverride(patch OverridePatch) (Sheet, error) {
	next := s
	next.Profile.Traits = slices.Clone(s.Profile.Traits)
	next.Profile.Interests = slices.Clone(s.Profile.Interests)
	next.Profile.Dislikes = slices.Clone(s.Profile.Dislikes)
	next.Base.People = slices.Clone(s.Base.People)
	next.Base.Voice.Avoids = slices.Clone(s.Base.Voice.Avoids)
	next.Boundaries = slices.Clone(s.Boundaries)
	next.trusted = slices.Clone(s.trusted)
	next.PhotoCatalog = slices.Clone(s.PhotoCatalog)

	nativeLang := LanguageTag(next.Profile.PrimaryLanguage)

	setStr := func(dst *NaturalText, src *string) {
		if src != nil {
			dst.Text = strings.TrimSpace(*src)
		}
	}
	setStr(&next.Profile.ShortQuote, patch.Quote)
	setStr(&next.Profile.AboutMeNative, patch.AboutNative)
	setStr(&next.Profile.AboutMe, patch.About)
	setStr(&next.Profile.HometownNote, patch.HometownNote)
	setStr(&next.Profile.ReplyPaceLabel, patch.PaceLabel)
	setStr(&next.Base.WeekdayAndWeekendRoutine, patch.Routine)
	setStr(&next.Base.MoneyContradiction.UsualBehavior, patch.MoneyUsual)
	setStr(&next.Base.MoneyContradiction.ExceptionAndTrigger, patch.MoneyException)
	setStr(&next.Base.Voice.RegisterAndProgression, patch.VoiceRegisterNote)
	setStr(&next.Base.Voice.LengthRhythmAndPunctuation, patch.LengthRhythm)

	if patch.LanguageVariety != nil {
		next.Profile.LanguageVariety = strings.TrimSpace(*patch.LanguageVariety)
	}
	if patch.VoiceRegister != nil {
		next.Profile.VoiceRegister = strings.TrimSpace(*patch.VoiceRegister)
	}
	if patch.ReplyTempo != nil {
		next.Profile.ReplyTempo = strings.TrimSpace(*patch.ReplyTempo)
	}
	if patch.ScheduleProfile != nil {
		next.Profile.ScheduleProfile = strings.TrimSpace(*patch.ScheduleProfile)
	}
	if patch.PhotoCadence != nil {
		next.Profile.PhotoCadence = strings.TrimSpace(*patch.PhotoCadence)
	}
	if patch.Traits != nil {
		traits := make([]string, 0, len(*patch.Traits))
		for _, item := range *patch.Traits {
			t := strings.TrimSpace(item)
			if t != "" && !slices.Contains(traits, t) {
				traits = append(traits, t)
			}
		}
		next.Profile.Traits = traits
	}
	if patch.Interests != nil {
		items, ok := toNaturalTexts(*patch.Interests, "ko")
		if !ok {
			return Sheet{}, errInvalid
		}
		next.Profile.Interests = items
	}
	if patch.Dislikes != nil {
		items, ok := toNaturalTexts(*patch.Dislikes, "ko")
		if !ok {
			return Sheet{}, errInvalid
		}
		next.Profile.Dislikes = items
	}
	if patch.Avoids != nil {
		items, ok := toNaturalTexts(*patch.Avoids, "ko")
		if !ok {
			return Sheet{}, errInvalid
		}
		next.Base.Voice.Avoids = items
	}
	if patch.Boundaries != nil {
		items, ok := toNaturalTexts(*patch.Boundaries, "ko")
		if !ok {
			return Sheet{}, errInvalid
		}
		next.Boundaries = items
	}
	if patch.People != nil {
		people := make([]Person, 0, len(*patch.People))
		for _, p := range *patch.People {
			people = append(people, Person{
				PersonID:              strings.TrimSpace(p.ID),
				RelationshipAndName:   NaturalText{Lang: "ko", Text: strings.TrimSpace(p.Relationship)},
				HistoryAndCurrentVibe: NaturalText{Lang: "ko", Text: strings.TrimSpace(p.History)},
			})
		}
		next.Base.People = people
	}
	if patch.Trusted != nil {
		trusted := make([]TrustedFact, 0, len(*patch.Trusted))
		for _, f := range *patch.Trusted {
			trusted = append(trusted, TrustedFact{
				Key:          strings.TrimSpace(f.Key),
				MinToneStage: f.MinToneStage,
				Detail:       NaturalText{Lang: "ko", Text: strings.TrimSpace(f.Detail)},
			})
		}
		next.trusted = trusted
	}
	if patch.SampleLetters != nil {
		if patch.SampleLetters.OrdinaryDay != nil {
			next.Base.Voice.SampleLetters.OrdinaryDay = NaturalText{
				Lang: nativeLang,
				Text: strings.TrimSpace(*patch.SampleLetters.OrdinaryDay),
			}
		}
		if patch.SampleLetters.AfterLongSilence != nil {
			next.Base.Voice.SampleLetters.AfterALongSilence = NaturalText{
				Lang: nativeLang,
				Text: strings.TrimSpace(*patch.SampleLetters.AfterLongSilence),
			}
		}
		if patch.SampleLetters.DisagreementOrBoundary != nil {
			next.Base.Voice.SampleLetters.DisagreementOrBoundary = NaturalText{
				Lang: nativeLang,
				Text: strings.TrimSpace(*patch.SampleLetters.DisagreementOrBoundary),
			}
		}
	}

	if !next.valid() || next.leaksTrusted() {
		return Sheet{}, errInvalid
	}
	return next, nil
}

func (s Sheet) leaksTrusted() bool {
	p, b, w := s.Profile, s.Base, s.InitialWorldState
	var parts []string
	add := func(items ...NaturalText) {
		for _, item := range items {
			parts = append(parts, item.Text)
		}
	}
	add(p.DisplayName, p.Hometown, p.CurrentCity, p.Country, p.ReplyPaceLabel, p.ShortQuote,
		p.AboutMeNative, p.AboutMe, p.HometownNoteNative, p.HometownNote, p.VisualBrief,
		w.CurrentStatus, w.ActiveGoalNote, w.DailyAnchors.MealNote, w.DailyAnchors.CommuteNote, w.DailyAnchors.SmallDetail,
		b.UpbringingAndHabit, b.EducationAndWork, b.WeekdayAndWeekendRoutine,
		b.MoneyContradiction.UsualBehavior, b.MoneyContradiction.ExceptionAndTrigger,
		b.Voice.RegisterAndProgression, b.Voice.LengthRhythmAndPunctuation, b.Voice.HumorAndEmojiPolicy,
		b.Voice.SampleLetters.OrdinaryDay, b.Voice.SampleLetters.AfterALongSilence, b.Voice.SampleLetters.DisagreementOrBoundary)
	add(p.Interests...)
	add(p.Dislikes...)
	add(b.Voice.Avoids...)
	add(s.Boundaries...)
	for _, rel := range b.People {
		add(rel.RelationshipAndName, rel.HistoryAndCurrentVibe)
	}
	for _, photo := range s.PhotoCatalog {
		add(photo.DefaultCaption)
	}
	public := strings.Join(parts, "\n")
	for _, fact := range s.trusted {
		if strings.Contains(public, fact.Detail.Text) || strings.Contains(s.Prompt(fact.MinToneStage-1), fact.Detail.Text) {
			return true
		}
	}
	return false
}
