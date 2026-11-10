//go:build !windows

package notify

import (
	"github.com/gen2brain/beeep"
)

func init() {
	beeep.AppName = "WavelogGate"
}

func alert(title, body string) error {
	return beeep.Notify(title, body, "")
}
