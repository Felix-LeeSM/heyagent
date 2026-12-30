package budget

import (
	"errors"
	"slices"
	"strings"
)

type ErrorCode string

const (
	ErrCodeBudget  ErrorCode = "E_BUDGET"
	ErrCodeTimeout ErrorCode = "E_TIMEOUT"
)

var (
	ErrLimit           = errors.New("budget unavailable")
	ErrInvalidSettings = errors.New("invalid budget settings")
)

type ModelRoutes struct {
	Reply  string `json:"reply,omitempty"`
	World  string `json:"world,omitempty"`
	Note   string `json:"note,omitempty"`
	Search string `json:"search,omitempty"`
}

type Settings struct {
	Limit  int64
	Models []string
	Routes ModelRoutes
	Paused bool
}

func ValidateSettings(limit *int64, models []string, paused *bool, allowedModels ...string) (Settings, error) {
	return ValidateSettingsWithRoutes(limit, models, nil, paused, allowedModels...)
}

func ValidateSettingsWithRoutes(limit *int64, models []string, routes *ModelRoutes, paused *bool, allowedModels ...string) (Settings, error) {
	if limit == nil || paused == nil || *limit < 0 {
		return Settings{}, ErrInvalidSettings
	}
	isAllowed := func(name string) bool {
		for _, allowed := range allowedModels {
			if allowed != "" && name == allowed {
				return true
			}
		}
		return false
	}
	if routes == nil {
		if models == nil || len(models) > 1 {
			return Settings{}, ErrInvalidSettings
		}
		if len(models) == 1 && !isAllowed(models[0]) {
			return Settings{}, ErrInvalidSettings
		}
		if !*paused && len(models) == 0 {
			return Settings{}, ErrInvalidSettings
		}
		copied := make([]string, len(models))
		copy(copied, models)
		var outRoutes ModelRoutes
		if len(copied) == 1 {
			outRoutes.Reply = copied[0]
		}
		return Settings{Limit: *limit, Models: copied, Routes: outRoutes, Paused: *paused}, nil
	}
	cleaned := ModelRoutes{
		Reply:  strings.TrimSpace(routes.Reply),
		World:  strings.TrimSpace(routes.World),
		Note:   strings.TrimSpace(routes.Note),
		Search: strings.TrimSpace(routes.Search),
	}
	if !*paused && cleaned.Reply == "" {
		return Settings{}, ErrInvalidSettings
	}
	var derived []string
	for _, name := range []string{cleaned.Reply, cleaned.World, cleaned.Note, cleaned.Search} {
		if name == "" {
			continue
		}
		if !isAllowed(name) {
			return Settings{}, ErrInvalidSettings
		}
		if !slices.Contains(derived, name) {
			derived = append(derived, name)
		}
	}
	if derived == nil {
		derived = []string{}
	}
	return Settings{Limit: *limit, Models: derived, Routes: cleaned, Paused: *paused}, nil
}

// Rates are microdollars per million tokens; Level selects Gemini 4 thinkingLevel with combined maxOutputTokens.
type Price struct {
	Input, CachedInput, Output, Thinking, Cap int64
	Level                                     string
}

const (
	PhotoInputTokens = 2048
	MaxExtraInput    = 8000
)

type Rates map[string]Price
type Usage struct{ Input, Cached, Output, Thinking int64 }

func validLevel(level string) bool {
	switch level {
	case "", "minimal", "low", "medium", "high", "xhigh":
		return true
	default:
		return false
	}
}

func (p Price) Cost(u Usage) (int64, error) {
	if !validLevel(p.Level) || p.Level != "" && p.Thinking != p.Output ||
		min(p.Input, p.Output) <= 0 || p.CachedInput < 0 || p.CachedInput > p.Input || p.Thinking < 0 || p.Cap < 0 || p.Cap > 1000000 || p.Cap > 0 && p.Thinking == 0 || max(p.Input, p.Output, p.Thinking) > 10000000000 ||
		min(u.Input, u.Cached, u.Output, u.Thinking) < 0 || u.Cached > u.Input || max(u.Input, u.Output, u.Thinking) > 100000000 {
		return 0, ErrLimit
	}
	cachedRate := p.Input
	if p.CachedInput > 0 {
		cachedRate = p.CachedInput
	}
	uncached := u.Input - u.Cached
	return (p.Input*uncached + cachedRate*u.Cached + p.Output*u.Output + p.Thinking*u.Thinking + 999999) / 1000000, nil
}

// CachedSavings returns microdollars saved by applying CachedInput instead of full Input on cached tokens.
func (p Price) CachedSavings(u Usage) int64 {
	if p.CachedInput <= 0 || p.CachedInput >= p.Input || u.Cached <= 0 || u.Cached > u.Input ||
		p.Input > 10000000000 || u.Cached > 100000000 {
		return 0
	}
	return ((p.Input - p.CachedInput) * u.Cached) / 1000000
}

// Level-based models share one generation ceiling across text and thinking.
func (p Price) Limits(reason string, world bool, photos, extraInput int) Usage {
	u := Usage{Input: 20000 + PhotoInputTokens*int64(photos) + int64(extraInput), Output: 2048, Thinking: p.Cap}
	if world {
		u.Input, u.Output = 4000, 800
	} else if reason == "work_search" || reason == "work_commentary" {
		u.Output = 8192
		if p.Level != "" {
			u.Thinking = 0
		}
	} else if reason == "note_explain" {
		u.Input, u.Output = 2000, 4096
		if p.Level != "" {
			u.Thinking = 0
		}
	}
	return u
}

func (p Price) Maximum(world bool, photos int) (int64, error) {
	return p.MaximumWithExtraInput(world, photos, 0)
}

func (p Price) MaximumWithExtraInput(world bool, photos, extraInput int) (int64, error) {
	if photos < 0 || photos > 4 || extraInput < 0 || extraInput > MaxExtraInput || world && (photos != 0 || extraInput != 0) {
		return 0, ErrLimit
	}
	return p.Cost(p.Limits("", world, photos, extraInput))
}

func (r Rates) Allows(available int64, model string, world bool, photos int) bool {
	return r.AllowsWithExtraInput(available, model, world, photos, 0)
}

func (r Rates) AllowsWithExtraInput(available int64, model string, world bool, photos, extraInput int) bool {
	cost, err := r[model].MaximumWithExtraInput(world, photos, extraInput)
	if err != nil || available < cost {
		return false
	}
	if world {
		for _, p := range r {
			reserve, err := p.Maximum(false, 4)
			if err != nil || available-cost < reserve {
				return false
			}
		}
	}
	return true
}

func (r Rates) AllowsDryRun(available int64, model string) bool {
	cost, err := r[model].Maximum(false, 0)
	if err != nil || available < cost {
		return false
	}
	for _, p := range r {
		reserve, err := p.Maximum(false, 4)
		if err != nil || available-cost < reserve {
			return false
		}
	}
	return true
}

type Waiting struct {
	ID            int64
	Status, Model string
	Photos        int
}

// Photos is the count selected by the same context fit used at reservation.
func (r Rates) Resume(available int64, pending []Waiting) []int64 {
	var ids []int64
	for _, job := range pending {
		if job.Status != "budget_hold" || !r.Allows(available, job.Model, false, job.Photos) {
			continue
		}
		cost, _ := r[job.Model].Maximum(false, job.Photos)
		available -= cost
		ids = append(ids, job.ID)
	}
	return ids
}
