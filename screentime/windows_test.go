package main

import (
	"testing"
	"time"
)

func TestConsoleActive(t *testing.T) {
	cases := []struct {
		name string
		text string
		want bool
	}{
		{
			name: "signed in at the console",
			text: " USERNAME              SESSIONNAME        ID  STATE   IDLE TIME  LOGON TIME\n>w                     console             1  Active      none  11/7/2026 9:14 AM\n",
			want: true,
		},
		{
			name: "signed in over remote desktop",
			text: " w                     rdp-tcp#0           2  Active          .  11/7/2026 9:20 AM\n",
			want: true,
		},
		{
			name: "disconnected session spends no screen time",
			text: " w                     console             1  Disc          12:04  11/7/2026 9:14 AM\n",
			want: false,
		},
		{
			name: "nobody signed in",
			text: "No User exists for *\n",
			want: false,
		},
		{
			name: "header only",
			text: " USERNAME              SESSIONNAME        ID  STATE   IDLE TIME  LOGON TIME\n",
			want: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := consoleActive(c.text); got != c.want {
				t.Fatalf("consoleActive(%q) = %v, want %v", c.text, got, c.want)
			}
		})
	}
}

func TestCredit(t *testing.T) {
	start := time.Date(2026, 11, 7, 9, 0, 0, 0, time.UTC)
	st := &State{SwitchS: map[string]int{}, PushedS: map[string]int{}}

	// The first sample only establishes the interval.
	st.Credit(start, true, 120)
	if st.WindowsS != 0 {
		t.Fatalf("first sample credited %d, want 0", st.WindowsS)
	}

	st.Credit(start.Add(time.Minute), true, 120)
	if st.WindowsS != 60 {
		t.Fatalf("one active minute credited %d, want 60", st.WindowsS)
	}

	// A session that is gone is not credited, however long the gap.
	st.Credit(start.Add(2*time.Minute), false, 120)
	if st.WindowsS != 60 {
		t.Fatalf("inactive gap credited to %d, want 60", st.WindowsS)
	}

	// A long gap (host suspend, PC unreachable) is capped at one interval.
	st.Credit(start.Add(5*time.Hour), true, 120)
	if st.WindowsS != 180 {
		t.Fatalf("capped gap credited to %d, want 180", st.WindowsS)
	}
}

func TestRolloverStartsWithAFreshDay(t *testing.T) {
	st := &State{
		Day:      "2026-11-07",
		WindowsS: 9000,
		SwitchS:  map[string]int{"XKW1": 600},
		PushedS:  map[string]int{"XKW1": 600},
		Tripped:  true,
		ForcedAt: time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC),
	}
	st.rollover(time.Date(2026, 11, 8, 0, 0, 1, 0, time.UTC))
	if st.Day != "2026-11-08" || st.WindowsS != 0 || st.Tripped || len(st.SwitchS) != 0 || !st.ForcedAt.IsZero() {
		t.Fatalf("rollover left yesterday behind: %+v", st)
	}
}

func TestStateIsSavedAndReloaded(t *testing.T) {
	path := t.TempDir() + "/state.json"
	now := time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)
	st, err := loadState(path, now)
	if err != nil {
		t.Fatal(err)
	}
	st.WindowsS = 3600
	st.SwitchS["XKW1"] = 1200
	st.PushedS["XKW1"] = 6000
	if err := st.save(path); err != nil {
		t.Fatal(err)
	}
	again, err := loadState(path, now)
	if err != nil {
		t.Fatal(err)
	}
	if again.WindowsS != 3600 || again.SwitchS["XKW1"] != 1200 || again.PushedS["XKW1"] != 6000 {
		t.Fatalf("reloaded %+v", again)
	}
}
