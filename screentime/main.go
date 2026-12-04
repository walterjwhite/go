// screentimed meters ONE shared pool of screen time across a household's
// devices, which supports a Windows desktop and Nintendo consoles, and
// enforces it: the desktop is sampled and signed out when the pool is spent,
// and each console's daily limit is adjusted through the vendor's
// parental-controls interface.
//
// The pool is the point: three hours is three hours across every device, not
// three hours each. The mechanism is that a console's limit is the budget minus
// what the *other* devices used, so its own playtime counts once, in the limit
// it already has. When the others have used the whole budget the limit equals
// the console's own playtime, which leaves it no time and terminates it.
package main

import (
	"flag"
	"log"
	"time"
)

func main() {
	configPath := flag.String("config", "/etc/screentime/config.json", "path to the JSON configuration")
	once := flag.Bool("once", false, "run one tick, then exit")
	flag.Parse()

	cfg, err := loadConfig(*configPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		log.Fatalf("timezone %q: %v", cfg.Timezone, err)
	}

	m := &meter{
		cfg:      cfg,
		loc:      loc,
		win:      newWindows(cfg.Windows),
		nintendo: &nintendo{driver: cfg.Driver, token: cfg.TokenPath, timezone: cfg.Timezone},
	}
	for {
		managed, err := m.tick()
		if err != nil {
			log.Printf("tick: %v", err)
		}
		if *once {
			return
		}
		// Poll often only on a managed day: on a free day there is nothing to
		// meter, and the consoles' own limits are left alone.
		wait := time.Duration(cfg.PollS) * time.Second
		if !managed {
			wait = time.Duration(cfg.IdleS) * time.Second
		}
		time.Sleep(wait)
	}
}
