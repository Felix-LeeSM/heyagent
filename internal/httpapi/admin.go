package httpapi

import (
	"net/http"
	"time"

	"github.com/Felix-LeeSM/heyagent/internal/auth"
	authstore "github.com/Felix-LeeSM/heyagent/internal/auth/store"
	billing "github.com/Felix-LeeSM/heyagent/internal/budget/store"
	mail "github.com/Felix-LeeSM/heyagent/internal/letters/store"
	"github.com/Felix-LeeSM/heyagent/internal/persona"
	"github.com/Felix-LeeSM/heyagent/internal/world"
	public "github.com/Felix-LeeSM/heyagent/internal/world/store"
	"github.com/Felix-LeeSM/heyagent/personas"
)

func (a API) RegisterAudit(mux *http.ServeMux, roster []persona.Sheet, workerEnabled bool, availableModels ...string) {
	available := make([]string, 0, len(availableModels))
	for _, m := range availableModels {
		if m != "" {
			available = append(available, m)
		}
	}
	mux.HandleFunc("GET /api/admin/llm-calls", a.Guard(true, a.calls))
	mux.HandleFunc("GET /api/admin/world-status", a.Guard(true, func(w http.ResponseWriter, r *http.Request, u auth.Account) {
		a.status(w, r, u, roster, workerEnabled, available)
	}))
	mux.HandleFunc("GET /api/admin/personas/{id}", a.Guard(true, func(w http.ResponseWriter, r *http.Request, _ auth.Account) {
		a.personaDetail(w, r, roster)
	}))
}

type adminCallView struct {
	ID           string    `json:"id"`
	Time         time.Time `json:"time"`
	Purpose      string    `json:"purpose"`
	Reason       string    `json:"reason"`
	User         *string   `json:"user"`
	Name         *string   `json:"name"`
	Handle       *string   `json:"handle"`
	Persona      *string   `json:"persona"`
	Ref          int64     `json:"ref"`
	Attempt      int       `json:"attempt"`
	Model        string    `json:"model"`
	Tier         string    `json:"tier"`
	Status       string    `json:"status"`
	Reserved     int64     `json:"reserved"`
	Cost         *int64    `json:"cost"`
	Input        *int64    `json:"input"`
	Cached       *int64    `json:"cached"`
	Output       *int64    `json:"output"`
	Thinking     *int64    `json:"thinking"`
	Latency      *int64    `json:"latency"`
	Error        *string   `json:"error"`
	Letters      int       `json:"letters"`
	Photos       *int      `json:"photos"`
	Catchup      bool      `json:"catchup"`
	ToolRound    int       `json:"toolRound"`
	ToolCalls    []string  `json:"toolCalls"`
	Diagnostic   *string   `json:"diagnostic"`
	FinishReason *string   `json:"finishReason"`
	SavedMicros  *int64    `json:"savedMicros"`
}

func (a API) calls(w http.ResponseWriter, r *http.Request, _ auth.Account) {
	ctx := r.Context()
	q := r.URL.Query()
	rows, err := a.Budget.ListCalls(ctx, billing.CallFilter{
		User:    q.Get("user"),
		Persona: q.Get("persona"),
		Reason:  q.Get("reason"),
		Status:  q.Get("status"),
	})
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	users, err := a.Accounts.ListUsers(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	userByID := make(map[string]authstore.AdminUser, len(users))
	for _, u := range users {
		userByID[u.ID] = u
	}
	refs := make([]mail.JobInputRef, 0, len(rows))
	for _, row := range rows {
		if row.ThreadID != nil {
			refs = append(refs, mail.JobInputRef{JobID: row.Ref, ThreadID: *row.ThreadID})
		}
	}
	counts, err := a.Mail.JobInputCounts(ctx, refs)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	result := make([]adminCallView, 0, len(rows))
	for _, row := range rows {
		item := adminCallView{
			ID:           row.ID,
			Time:         row.Time,
			Purpose:      row.Purpose,
			Reason:       row.Reason,
			User:         row.User,
			Persona:      row.Persona,
			Ref:          row.Ref,
			Attempt:      row.Attempt,
			Model:        row.Model,
			Tier:         row.Tier,
			Status:       row.Status,
			Reserved:     row.Reserved,
			Cost:         row.Cost,
			Input:        row.Input,
			Cached:       row.Cached,
			Output:       row.Output,
			Thinking:     row.Thinking,
			Latency:      row.Latency,
			Error:        row.Error,
			Photos:       row.Photos,
			Catchup:      row.Catchup,
			ToolRound:    row.ToolRound,
			ToolCalls:    row.ToolCalls,
			Diagnostic:   row.Diagnostic,
			FinishReason: row.FinishReason,
			SavedMicros:  row.SavedMicros,
		}
		if item.ToolCalls == nil {
			item.ToolCalls = []string{}
		}
		if row.User != nil {
			if u, ok := userByID[*row.User]; ok {
				item.Name = u.Name
				item.Handle = u.Handle
			}
		}
		if row.ThreadID != nil {
			item.Letters = counts[mail.JobInputRef{JobID: row.Ref, ThreadID: *row.ThreadID}]
		}
		result = append(result, item)
	}
	respond(w, result)
}

type adminModelRate struct {
	Input       int64 `json:"input"`
	CachedInput int64 `json:"cachedInput"`
	Output      int64 `json:"output"`
}

type adminPersonaView struct {
	public.AdminPersona
	Name     string `json:"name,omitempty"`
	City     string `json:"city,omitempty"`
	Country  string `json:"country,omitempty"`
	Language string `json:"language,omitempty"`
	Job      string `json:"job,omitempty"`
	Zone     string `json:"zone,omitempty"`
}

func (a API) status(w http.ResponseWriter, r *http.Request, _ auth.Account, roster []persona.Sheet, workerEnabled bool, availableModels []string) {
	ctx := r.Context()
	settings, err := a.Budget.GetSettings(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	states, err := a.World.ListAdminStates(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	users, err := a.Accounts.ListUsers(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	queue, err := a.Mail.ListActiveJobs(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	byID := make(map[string]persona.Sheet, len(roster))
	languages := make(map[string]string, len(roster))
	for _, s := range roster {
		if s.PersonaID == "" {
			continue
		}
		byID[s.PersonaID] = s
		languages[s.PersonaID] = s.Profile.PrimaryLanguage
	}
	catalog := personas.WorkCatalog()
	dbCatalog, err := a.World.LoadWorksCatalog(ctx)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	people := make([]adminPersonaView, 0, len(states))
	for _, st := range states {
		if st.SeasonDigests == nil {
			st.SeasonDigests = []world.SeasonDigest{}
		}
		if st.Episodes == nil {
			st.Episodes = []public.AdminEpisode{}
		}
		for i := range st.Episodes {
			if st.Episodes[i].Keywords == nil {
				st.Episodes[i].Keywords = []string{}
			}
		}
		if st.Events == nil {
			st.Events = []public.AdminEvent{}
		}
		for i := range st.Events {
			ev := &st.Events[i]
			if entry, ok := dbCatalog[ev.WorkID]; ok {
				ev.Title = entry.Title
				ev.Category = entry.Category
				ev.Summary = entry.Summary
				ev.EventPeriod = entry.EventPeriod
				if entry.Source == "seed" {
					ev.Source = "catalog"
				} else {
					ev.Source = entry.Source
				}
			} else if w, ok := catalog[ev.WorkID]; ok {
				ev.Title = w.Title
				ev.Category = w.Category
				ev.Source = "catalog"
			} else {
				ev.Title = ev.WorkID
				ev.Category = "other"
				ev.Source = "unknown"
			}
		}
		v := adminPersonaView{AdminPersona: st}
		if s, found := byID[st.ID]; found {
			v.Name = s.Profile.DisplayName.Text
			v.City = s.Profile.CurrentCity.Text
			v.Country = s.Profile.Country.Text
			v.Language = s.Profile.PrimaryLanguage
			v.Job = s.Base.EducationAndWork.Text
			v.Zone = s.Profile.TimeZone
		}
		people = append(people, v)
	}
	if users == nil {
		users = []authstore.AdminUser{}
	}
	if queue == nil {
		queue = []mail.AdminJob{}
	}
	modelRates := make(map[string]adminModelRate, len(a.Budget.Rates))
	for name, p := range a.Budget.Rates {
		if name == "" {
			continue
		}
		modelRates[name] = adminModelRate{
			Input:       p.Input,
			CachedInput: p.CachedInput,
			Output:      p.Output,
		}
	}
	respond(w, map[string]any{
		"searchQueries": settings.SearchQueries, "searchPending": settings.SearchPending, "searchLimit": billing.MonthlySearchLimit,
		"limit":           settings.Limit,
		"paused":          settings.Paused,
		"models":          settings.Models,
		"modelRoutes":     settings.ModelRoutes,
		"availableModels": availableModels,
		"modelRates":      modelRates,
		"scheduler":       settings.Scheduler,
		"lastActive":      settings.LastActive,
		"time":            settings.Time,
		"people":          people,
		"users":           users,
		"queue":           queue,
		"languages":       languages,
		"workerEnabled":   workerEnabled,
	})
}

func textsOf(items []persona.NaturalText) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, item.Text)
	}
	return out
}

func personaDetailView(found persona.Sheet, overridden bool) map[string]any {
	p := found.Profile
	b := found.Base
	wstate := found.InitialWorldState
	people := make([]map[string]string, 0, len(b.People))
	for _, person := range b.People {
		people = append(people, map[string]string{
			"id":           person.PersonID,
			"relationship": person.RelationshipAndName.Text,
			"history":      person.HistoryAndCurrentVibe.Text,
		})
	}
	trusted := make([]map[string]any, 0)
	for _, fact := range found.TrustedFacts() {
		trusted = append(trusted, map[string]any{
			"key":          fact.Key,
			"minToneStage": fact.MinToneStage,
			"detail":       fact.Detail.Text,
		})
	}
	photos := make([]map[string]any, 0, len(found.PhotoCatalog))
	for _, photo := range found.PhotoCatalog {
		photos = append(photos, map[string]any{
			"id":      photo.PhotoID,
			"tags":    photo.EpisodeTags,
			"caption": photo.DefaultCaption.Text,
		})
	}
	return map[string]any{
		"id":         found.PersonaID,
		"version":    found.Version,
		"asOf":       found.AsOf,
		"overridden": overridden,
		"profile": map[string]any{
			"name":               p.DisplayName.Text,
			"handle":             p.Handle,
			"language":           p.PrimaryLanguage,
			"languageVariety":    p.LanguageVariety,
			"voiceRegister":      p.VoiceRegister,
			"gender":             p.Gender,
			"birthDate":          p.BirthDate,
			"age":                p.DisplayAge,
			"hometown":           p.Hometown.Text,
			"city":               p.CurrentCity.Text,
			"country":            p.Country.Text,
			"zone":               p.TimeZone,
			"distanceKm":         p.DistanceKm,
			"replyTempo":         p.ReplyTempo,
			"scheduleProfile":    p.ScheduleProfile,
			"photoCadence":       p.PhotoCadence,
			"paceLabel":          p.ReplyPaceLabel.Text,
			"traits":             p.Traits,
			"interests":          textsOf(p.Interests),
			"dislikes":           textsOf(p.Dislikes),
			"quote":              p.ShortQuote.Text,
			"aboutNative":        p.AboutMeNative.Text,
			"about":              p.AboutMe.Text,
			"hometownNoteNative": p.HometownNoteNative.Text,
			"hometownNote":       p.HometownNote.Text,
			"avatarPhotoId":      p.AvatarPhotoID,
			"visualBrief":        p.VisualBrief.Text,
		},
		"initialWorldState": map[string]any{
			"currentStatus":  wstate.CurrentStatus.Text,
			"activeGoalNote": wstate.ActiveGoalNote.Text,
			"anchors": map[string]string{
				"meal":    wstate.DailyAnchors.MealNote.Text,
				"commute": wstate.DailyAnchors.CommuteNote.Text,
				"detail":  wstate.DailyAnchors.SmallDetail.Text,
			},
		},
		"base": map[string]any{
			"upbringingAndHabit":       b.UpbringingAndHabit.Text,
			"educationAndWork":         b.EducationAndWork.Text,
			"weekdayAndWeekendRoutine": b.WeekdayAndWeekendRoutine.Text,
			"moneyContradiction": map[string]string{
				"usual":     b.MoneyContradiction.UsualBehavior.Text,
				"exception": b.MoneyContradiction.ExceptionAndTrigger.Text,
			},
			"people": people,
			"voice": map[string]any{
				"register":     b.Voice.RegisterAndProgression.Text,
				"lengthRhythm": b.Voice.LengthRhythmAndPunctuation.Text,
				"humorEmoji":   b.Voice.HumorAndEmojiPolicy.Text,
				"avoids":       textsOf(b.Voice.Avoids),
				"sampleLetters": map[string]string{
					"ordinaryDay":            b.Voice.SampleLetters.OrdinaryDay.Text,
					"afterLongSilence":       b.Voice.SampleLetters.AfterALongSilence.Text,
					"disagreementOrBoundary": b.Voice.SampleLetters.DisagreementOrBoundary.Text,
				},
			},
		},
		"trusted":      trusted,
		"boundaries":   textsOf(found.Boundaries),
		"photoCatalog": photos,
		"prompts": map[string]string{
			"world":  found.WorldPrompt(),
			"stage1": found.Prompt(1),
			"stage2": found.Prompt(2),
			"stage3": found.Prompt(3),
		},
	}
}

func (a API) personaDetail(w http.ResponseWriter, r *http.Request, roster []persona.Sheet) {
	id := r.PathValue("id")
	var found *persona.Sheet
	for i := range roster {
		if roster[i].PersonaID == id && id != "" {
			found = &roster[i]
			break
		}
	}
	if found == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	eff, overridden, err := a.World.EffectiveSheet(r.Context(), *found)
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	respond(w, personaDetailView(eff, overridden))
}
