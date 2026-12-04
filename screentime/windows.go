package main

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// windows is the desktop's side of the pool, reached over the network. The
// host key is accepted on first use: re-imaging the host changes the key, and
// pinning it by hand is a documented manual step.
type windows struct {
	cfg Windows
}

func newWindows(cfg Windows) *windows {
	return &windows{cfg: cfg}
}

func (w *windows) ConsoleActive() (bool, error) {
	out, err := w.run("quser")
	if err != nil {
		return false, err
	}
	return consoleActive(out), nil
}

func (w *windows) LogOff() error {
	_, err := w.run(fmt.Sprintf(`schtasks /run /tn "%s"`, w.cfg.LogoffTask))
	return err
}

func (w *windows) run(remote string) (string, error) {
	args := []string{
		"-F", "/dev/null",
		"-o", "BatchMode=yes",
		"-o", "StrictHostKeyChecking=accept-new",
		"-o", "ConnectTimeout=10",
	}
	if w.cfg.Identity != "" {
		args = append(args, "-i", w.cfg.Identity)
	}
	args = append(args, w.cfg.Target, remote)
	out, err := exec.Command("ssh", args...).Output()
	if err != nil {
		return "", fmt.Errorf("ssh %s %q: %w", w.cfg.Target, remote, err)
	}
	return string(out), nil
}

// sessionLine matches one row of `quser` output:
//
//	USERNAME   SESSIONNAME   ID  STATE   IDLE TIME  LOGON TIME
//	w          console        1  Active       none  11/7/2026 9:14 AM
//
// The header does not match (its ID column is the word "ID"), and neither does
// "No User exists for *".
var sessionLine = regexp.MustCompile(`^\s*\S+\s+\S+\s+(?:\d+|Disc)\s+(\w+)`)

// consoleActive reports whether an interactive session is in use. Only "Active"
// counts: a disconnected or listening session is not spending screen time.
func consoleActive(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		if match := sessionLine.FindStringSubmatch(line); match != nil {
			if strings.EqualFold(match[1], "Active") {
				return true
			}
		}
	}
	return false
}
