package world

import (
	"errors"
	"time"
)

const period = 84 * time.Hour
const relaxedPeriod = 14 * 24 * time.Hour
const lowPeriod = 30 * 24 * time.Hour
const idle = 14 * 24 * time.Hour
const relaxedAfter = 14 * 24 * time.Hour
const lowAfter = 45 * 24 * time.Hour
const dormantAfter = 90 * 24 * time.Hour

func DecayTier(now, lastInteraction time.Time) string {
	if lastInteraction.IsZero() {
		return "dormant"
	}
	elapsed := now.Sub(lastInteraction)
	switch {
	case elapsed < relaxedAfter:
		return "active"
	case elapsed < lowAfter:
		return "relaxed"
	case elapsed < dormantAfter:
		return "low"
	default:
		return "dormant"
	}
}

func DecayInterval(now, lastInteraction time.Time) (time.Duration, bool) {
	switch DecayTier(now, lastInteraction) {
	case "active":
		return period, true
	case "relaxed":
		return relaxedPeriod, true
	case "low":
		return lowPeriod, true
	default:
		return 0, false
	}
}

func NextSlotFor(now time.Time, index, total int, interval time.Duration) time.Time {
	if total < 1 {
		total = 1
	}
	if interval <= 0 {
		interval = period
	}
	seconds := int64(interval / time.Second)
	if seconds < 1 {
		seconds = int64(period / time.Second)
	}
	offset := int64(index) * seconds / int64(total)
	delta := seconds - ((now.Unix()-offset)%seconds+seconds)%seconds
	return time.Unix(now.Unix()+delta, 0).UTC()
}

func NextSlot(now time.Time, index int) time.Time {
	return NextSlotFor(now, index, 16, period)
}

type Tick struct {
	Status             string
	Attempts           int
	Next, Retry, Lease time.Time
	LastInteraction    time.Time
	Generation         int64
	Catchup            bool
}

type Scheduler struct {
	State  string
	Last   time.Time
	People []Tick
}

func (s Scheduler) Sync(now time.Time, activity bool) Scheduler {
	first := s.Last.IsZero()
	asleep := !first && (s.State == "paused_idle" || now.Sub(s.Last) >= idle)
	if !activity {
		switch {
		case first:
			s.State = "awaiting_first_login"
		case asleep:
			s.State = "paused_idle"
		}
		return s
	}
	s.State = "active"
	if s.Last.Before(now) {
		s.Last = now
	}
	if first || asleep {
		people := make([]Tick, len(s.People))
		total := len(s.People)
		for i, p := range s.People {
			status := "ok"
			if p.Status == "paused" {
				status = "paused"
			}
			interval, active := DecayInterval(now, p.LastInteraction)
			if !active {
				interval = period
			}
			people[i] = Tick{
				Status:          status,
				Next:            NextSlotFor(now, i, total, interval),
				LastInteraction: p.LastInteraction,
				Generation:      p.Generation + 1,
				Catchup:         asleep && active,
			}
		}
		s.People = people
	}
	return s
}

func (s Scheduler) Claim(now time.Time, index int) (Tick, bool) {
	if index < 0 || index >= len(s.People) || s.Sync(now, false).State != "active" {
		return Tick{}, false
	}
	p := s.People[index]
	if p.Status == "paused" || p.Lease.After(now) {
		return Tick{}, false
	}
	interval, active := DecayInterval(now, p.LastInteraction)
	if !active && !p.Catchup {
		return Tick{}, false
	}
	if !active {
		interval = period
	}
	if p.Status == "retrying" {
		if p.Retry.IsZero() || now.Before(p.Retry) {
			return Tick{}, false
		}
	} else if !p.Catchup && now.Before(p.Next) {
		return Tick{}, false
	}
	p.Catchup = p.Catchup || now.Sub(p.Next) >= interval
	p.Generation++
	return p, true
}

func (p Tick) Finish(now time.Time, index int, success bool) Tick {
	return p.FinishFor(now, index, 16, success)
}

func (p Tick) FinishFor(now time.Time, index, total int, success bool) Tick {
	delays := [...]time.Duration{10 * time.Minute, 30 * time.Minute, 2 * time.Hour}
	if !success && p.Attempts >= 0 && p.Attempts < len(delays) {
		p.Lease = time.Time{}
		p.Retry = now.Add(delays[p.Attempts])
		p.Attempts++
		p.Status = "retrying"
		return p
	}
	status := "ok"
	if !success {
		status = "error"
	}
	interval, active := DecayInterval(now, p.LastInteraction)
	if !active {
		interval = period
	}
	return Tick{
		Status:          status,
		Next:            NextSlotFor(now, index, total, interval),
		LastInteraction: p.LastInteraction,
		Generation:      p.Generation,
	}
}

func Density(roll uint64) string {
	switch {
	case roll%100 < 60:
		return "routine_variation"
	case roll%100 < 85:
		return "goal_progress_or_hiccup"
	default:
		return "social_or_local_happening"
	}
}

func Schedule(localSent time.Time, tempo, profile string, jitter int) (time.Time, error) {
	ranges := map[string][2]int{"hours_to_day": {3, 24}, "half_day_to_day": {12, 24}, "day_to_few_days": {24, 72}, "weekend_batch": {12, 36}}
	hours, ok := ranges[tempo]
	if !ok || jitter < 0 || jitter > 1000 {
		return time.Time{}, errors.New("invalid tempo")
	}
	t := localSent.Add(time.Duration(hours[0]*60+(hours[1]-hours[0])*60*jitter/1000) * time.Minute)
	for {
		weekend := t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
		h := t.Hour()
		var busy bool
		switch profile {
		case "weekday_office":
			busy = !weekend && h >= 9 && h < 18
		case "evening_shift":
			busy = h >= 16 && h < 22
		case "flexible_remote":
			busy = !weekend && h >= 11 && h < 15
		case "weekend_retail":
			busy = weekend && h >= 10 && h < 19
		default:
			return time.Time{}, errors.New("invalid schedule")
		}
		if !busy && h*60+t.Minute() >= 450 && (tempo != "weekend_batch" || weekend) {
			return t, nil
		}
		t = t.Add(time.Minute)
	}
}

func Delivery(written, previous time.Time, km int) time.Time {
	delay := min(6, max(1, (min(km, 12000)+1000)/2000))
	due := written.Add(time.Duration(delay) * time.Hour)
	if previous.After(due) {
		return previous
	}
	return due
}

func Visible(occurred, written time.Time) bool { return !occurred.After(written) }
