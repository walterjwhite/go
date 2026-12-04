package main

import (
	"testing"
	"time"
)

func TestLimitForSharesOnePool(t *testing.T) {
	cases := []struct {
		name   string
		budget int
		usage  Usage
		self   string
		want   int
	}{
		{"nothing spent", 10800, Usage{"windows": 0, "switch-a": 0}, "switch-a", 10800},
		{"the desktop spent an hour", 10800, Usage{"windows": 3600, "switch-a": 0}, "switch-a", 7200},
		// Its own hour is already inside its own limit, so it is not deducted
		// again: 3h budget, 30m on the PC, 30m on this console -> 2h30m left.
		{"its own playtime is not deducted twice", 10800, Usage{"windows": 1800, "switch-a": 1800}, "switch-a", 9000},
		{"the other console spent the pool", 10800, Usage{"switch-a": 0, "switch-b": 10800}, "switch-a", 0},
		{"an exhausted pool is zero, never negative", 3600, Usage{"windows": 9000}, "switch-a", 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.usage.LimitFor(c.budget, c.self); got != c.want {
				t.Fatalf("LimitFor(%d, %q) = %d, want %d", c.budget, c.self, got, c.want)
			}
		})
	}
}

func TestQuantiseRoundsDownToAStep(t *testing.T) {
	cases := []struct{ in, step, want int }{
		{0, 300, 0},
		{299, 300, 0},
		{300, 300, 300},
		{7250, 300, 7200},
		{10800, 300, 10800},
		{90, 0, 90},
	}
	for _, c := range cases {
		if got := Quantise(c.in, c.step); got != c.want {
			t.Fatalf("Quantise(%d, %d) = %d, want %d", c.in, c.step, got, c.want)
		}
	}
}

func TestBudgetForIsFlatOnSunday(t *testing.T) {
	at := func(m int) *int { return &m }
	weekly := map[string]*int{"sat": at(180), "sun": at(60), "mon": nil}
	saturday := time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)

	cases := []struct {
		name    string
		day     time.Time
		want    int
		managed bool
	}{
		// A flat hour on Sunday, however much of Saturday went unused: unused
		// time is not banked, it is a reward for stopping early.
		{"saturday", saturday, 10800, true},
		{"sunday", saturday.AddDate(0, 0, 1), 3600, true},
		{"monday is explicitly null", saturday.AddDate(0, 0, 2), 0, false},
		{"tuesday is absent", saturday.AddDate(0, 0, 3), 0, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, managed := BudgetFor(weekly, c.day)
			if got != c.want || managed != c.managed {
				t.Fatalf("BudgetFor(%s) = %d, %v; want %d, %v", c.day.Weekday(), got, managed, c.want, c.managed)
			}
		})
	}
}
