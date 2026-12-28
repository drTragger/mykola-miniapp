// Package power runs host shutdown/reboot on behalf of the Telegram bot and the Mini App API.
package power

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"
)

type Action string

const (
	Poweroff Action = "poweroff"
	Reboot   Action = "reboot"
)

// Parse maps user input to a known action; anything else is rejected.
func Parse(s string) (Action, bool) {
	switch Action(strings.ToLower(strings.TrimSpace(s))) {
	case Poweroff:
		return Poweroff, true
	case Reboot:
		return Reboot, true
	default:
		return "", false
	}
}

// Run executes the action. A polkit rule (server/polkit) allows it without root.
// It is a variable so tests can replace it.
var Run = func(a Action) error {
	out, err := exec.Command("systemctl", "--no-ask-password", string(a)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl %s: %w: %s", a, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Schedule runs the action after delay, so the caller can still deliver its reply first.
func Schedule(a Action, delay time.Duration) {
	go func() {
		time.Sleep(delay)
		if err := Run(a); err != nil {
			log.Printf("power action failed: %v", err)
			return
		}
		log.Printf("power action started: %s", a)
	}()
}
