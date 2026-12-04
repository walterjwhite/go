package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// nintendo talks to a driver sidecar: one JSON object per line, one process
// per call. The sidecar owns the vendor's private-API client; this process
// owns the policy and never parses a vendor response itself.
type nintendo struct {
	driver   string
	token    string
	timezone string
}

type switchUsage struct {
	Serial  string
	Seconds int
}

type driverRequest struct {
	Op     string         `json:"op"`
	Limits map[string]int `json:"limits_minutes,omitempty"`
	Forced bool           `json:"forced,omitempty"`
}

type driverResponse struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
	Usage []struct {
		Serial  string `json:"serial"`
		Seconds int    `json:"today_playtime_s"`
	} `json:"usage"`
}

func (n *nintendo) Usage() ([]switchUsage, error) {
	resp, err := n.call(driverRequest{Op: "usage"})
	if err != nil {
		return nil, err
	}
	usage := make([]switchUsage, 0, len(resp.Usage))
	for _, u := range resp.Usage {
		usage = append(usage, switchUsage{Serial: u.Serial, Seconds: u.Seconds})
	}
	return usage, nil
}

// SetLimit pushes one console's limit for today, in minutes. Forced means the
// pool is spent: the limit is zero and the console terminates the session
// rather than merely warning about it.
func (n *nintendo) SetLimit(serial string, minutes int, forced bool) error {
	_, err := n.call(driverRequest{
		Op:     "limit",
		Limits: map[string]int{serial: minutes},
		Forced: forced,
	})
	return err
}

func (n *nintendo) call(req driverRequest) (*driverResponse, error) {
	raw, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(n.driver, "--token-file", n.token, "--timezone", n.timezone)
	cmd.Stdin = bytes.NewReader(append(raw, '\n'))
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", n.driver, err)
	}
	resp := &driverResponse{}
	if err := json.Unmarshal(out, resp); err != nil {
		return nil, fmt.Errorf("%s: unreadable response %q: %w", n.driver, strings.TrimSpace(string(out)), err)
	}
	if !resp.OK {
		return resp, fmt.Errorf("nintendo: %s", resp.Error)
	}
	return resp, nil
}
