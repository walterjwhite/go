package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	stateVersion = 1
	windowsID    = "windows"
)

// State is the daemon's memory. It is written on every tick, so a restart, a
// crash or a reboot resumes the day instead of handing out a fresh budget;
// `tripped` is kept until midnight for the same reason.
type State struct {
	Version   int            `json:"version"`
	Day       string         `json:"day"`
	WindowsS  int            `json:"windows_used_s"`
	SwitchS   map[string]int `json:"switch_used_s"`  // by console serial
	PushedS   map[string]int `json:"pushed_limit_s"` // by console serial
	Tripped   bool           `json:"tripped"`
	ForcedAt  time.Time      `json:"forced_at"`
	SampledAt time.Time      `json:"sampled_at"`
}

func loadState(path string, now time.Time) (*State, error) {
	st := &State{Version: stateVersion, SwitchS: map[string]int{}, PushedS: map[string]int{}}
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, st); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	}
	if st.SwitchS == nil {
		st.SwitchS = map[string]int{}
	}
	if st.PushedS == nil {
		st.PushedS = map[string]int{}
	}
	st.rollover(now)
	return st, nil
}

// rollover starts a new day: yesterday's usage says nothing about today, and a
// stale "tripped" would lock the devices out of a new budget.
func (s *State) rollover(now time.Time) {
	day := now.Format("2006-01-02")
	if s.Day == day {
		return
	}
	s.Day = day
	s.WindowsS = 0
	s.SwitchS = map[string]int{}
	s.PushedS = map[string]int{}
	s.Tripped = false
	s.ForcedAt = time.Time{}
	s.SampledAt = time.Time{}
}

func (s *State) save(path string) error {
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".tmp")
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Usage is the pool's view of today. Console playtime is keyed by configured id
// here and by serial in the file, because the serial is the API's name for a
// console and the id is the config's.
func (s *State) Usage(cfg *Config) Usage {
	usage := Usage{windowsID: s.WindowsS}
	for _, sw := range cfg.Switches {
		usage[sw.ID] = s.SwitchS[sw.Serial]
	}
	return usage
}

// Credit adds the time since the last Windows sample when an interactive
// session was signed in at both ends of it. Sampling rather than pairing
// logon/logoff events: a crash or a hard power-off leaves no logoff behind, and
// a locked or sleeping machine raises no event at all. A gap longer than one
// polling interval (a host suspend, an outage) is not credited in full, so a
// stale host cannot charge the household for a whole night.
func (s *State) Credit(now time.Time, active bool, max int) {
	if active && !s.SampledAt.IsZero() {
		delta := int(now.Sub(s.SampledAt).Seconds())
		if delta > max {
			delta = max
		}
		if delta > 0 {
			s.WindowsS += delta
		}
	}
	s.SampledAt = now
}

// ForceDue reports whether the consoles should be told again that the pool is
// spent: a slow retry for a console that was offline when it ran out.
func (s *State) ForceDue(now time.Time, every time.Duration) bool {
	return now.Sub(s.ForcedAt) >= every
}
