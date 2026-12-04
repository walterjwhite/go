package main

import (
	"log"
	"time"
)

// forceEvery is how often the consoles are told again that the pool is spent.
// The consoles latch the pushed limit themselves, so an exhausted pool
// re-writes it every five minutes rather than every tick.
const forceEvery = 5 * time.Minute

// meter is what one tick needs: the configuration, the household's calendar
// (its day, not UTC's) and the device sources.
type meter struct {
	cfg      *Config
	loc      *time.Location
	win      windowsSource
	nintendo nintendoSource
}

type windowsSource interface {
	ConsoleActive() (bool, error)
	LogOff() error
}

type nintendoSource interface {
	Usage() ([]switchUsage, error)
	SetLimit(serial string, minutes int, forced bool) error
}

// tick samples both sources, folds the samples into the shared pool and
// enforces the pool's budget. It reports whether today is pooled at all.
//
// Every step is idempotent: enforcement that fails (a console offline, the PC
// unreachable) is simply retried on the next tick, and the state file still
// records what was already done.
func (m *meter) tick() (bool, error) {
	now := time.Now().In(m.loc)
	st, err := loadState(m.cfg.StatePath, now)
	if err != nil {
		return false, err
	}
	budget, managed := BudgetFor(m.cfg.WeeklyMinutes, now)
	if !managed {
		return false, st.save(m.cfg.StatePath)
	}

	active := m.sampleWindows(now, st)
	m.sampleSwitches(st)

	usage := st.Usage(m.cfg)
	if !st.Tripped && usage.Total() >= budget {
		st.Tripped = true
		log.Printf("pool spent: %s of %s used", minutes(usage.Total()), minutes(budget))
	}
	m.enforceSwitches(st, usage, budget, now)
	m.enforceWindows(st, active)
	return true, st.save(m.cfg.StatePath)
}

func (m *meter) sampleWindows(now time.Time, st *State) bool {
	active, err := m.win.ConsoleActive()
	if err != nil {
		// Leave SampledAt alone: the next successful sample credits the gap,
		// capped, rather than losing it.
		log.Printf("windows: %v", err)
		return false
	}
	st.Credit(now, active, m.cfg.PollS*2)
	return active
}

func (m *meter) sampleSwitches(st *State) {
	usage, err := m.nintendo.Usage()
	if err != nil {
		log.Printf("nintendo: %v", err)
		return
	}
	for _, u := range usage {
		// The console's own counter is authoritative but lags a sync, so keep
		// the largest value seen: metered time must never go backwards.
		if u.Seconds > st.SwitchS[u.Serial] {
			st.SwitchS[u.Serial] = u.Seconds
		}
	}
}

// enforceSwitches sets each console's limit while the pool has time left, and
// terminates all of them once it is spent.
func (m *meter) enforceSwitches(st *State, usage Usage, budget int, now time.Time) {
	if st.Tripped {
		if !st.ForceDue(now, forceEvery) {
			return
		}
		for _, sw := range m.cfg.Switches {
			if err := m.nintendo.SetLimit(sw.Serial, 0, true); err != nil {
				log.Printf("switch %s: %v", sw.ID, err)
				continue
			}
			st.PushedS[sw.Serial] = 0
		}
		st.ForcedAt = now
		return
	}
	for _, sw := range m.cfg.Switches {
		limit := Quantise(usage.LimitFor(budget, sw.ID), m.cfg.QuantumS)
		if previous, pushed := st.PushedS[sw.Serial]; pushed && previous == limit {
			continue
		}
		if err := m.nintendo.SetLimit(sw.Serial, limit/60, false); err != nil {
			log.Printf("switch %s: %v", sw.ID, err)
			continue
		}
		st.PushedS[sw.Serial] = limit
	}
}

// enforceWindows signs the desktop's interactive session off once the pool is
// spent. The sign-out runs as a scheduled task on the PC: a plain remote
// logoff would end the management session, not the interactive one.
func (m *meter) enforceWindows(st *State, active bool) {
	if !st.Tripped || !active {
		return
	}
	if err := m.win.LogOff(); err != nil {
		log.Printf("windows logoff: %v", err)
		return
	}
	log.Printf("windows: signed the interactive session off")
}

func minutes(seconds int) string {
	return (time.Duration(seconds) * time.Second).Truncate(time.Minute).String()
}
