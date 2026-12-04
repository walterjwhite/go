package main

import (
	"strings"
	"time"
)

// Usage is seconds spent today, keyed by device id (windowsID or a switch's
// configured id).
type Usage map[string]int

func (u Usage) Total() int {
	total := 0
	for _, spent := range u {
		total += spent
	}
	return total
}

// LimitFor is the console limit that makes the devices share one pool. A
// console's own playtime already counts against its own limit, so the limit it
// needs is the budget minus what every OTHER device used. Self is excluded on
// purpose: including it would charge its playtime twice and lock it early.
func (u Usage) LimitFor(budget int, self string) int {
	others := 0
	for id, spent := range u {
		if id != self {
			others += spent
		}
	}
	if others >= budget {
		return 0
	}
	return budget - others
}

// Quantise rounds a limit down to the next step, so a push happens only when it
// moves by at least one step. Rounding down (never up) keeps the pool the
// household was promised.
func Quantise(seconds, step int) int {
	if step <= 0 {
		return seconds
	}
	return seconds - seconds%step
}

// BudgetFor returns today's pool budget in seconds and whether today is pooled
// at all. Unpooled days are the ones the daemon must not touch: their limits
// belong to whoever set them on the console.
func BudgetFor(weekly map[string]*int, day time.Time) (int, bool) {
	key := strings.ToLower(day.Weekday().String()[:3])
	minutes, ok := weekly[key]
	if !ok || minutes == nil {
		return 0, false
	}
	return *minutes * 60, true
}
