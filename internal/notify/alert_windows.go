//go:build windows

package notify

import (
	"bytes"
	"encoding/xml"
	"fmt"

	"git.sr.ht/~jackmordaunt/go-toast/v2/wintoast"
)

// ponytail: COM-only toast (no PowerShell fallback) — hidden powershell
// spawns from an unsigned exe feed Defender ML heuristics. Fallback path:
// notification simply errors and gets logged by the caller.
func alert(title, body string) error {
	var xmlBuf bytes.Buffer
	xmlEscape(&xmlBuf, title)
	escTitle := xmlBuf.String()
	xmlBuf.Reset()
	xmlEscape(&xmlBuf, body)

	xml := fmt.Sprintf(`<toast><visual><binding template="ToastText02">`+
		`<text id="1">%s</text><text id="2">%s</text>`+
		`</binding></visual></toast>`, escTitle, xmlBuf.String())

	if err := wintoast.SetAppData(wintoast.AppData{AppID: "WavelogGate"}); err != nil {
		return fmt.Errorf("configuring registry: %w", err)
	}
	return wintoast.Push("WavelogGate", xml)
}

func xmlEscape(w *bytes.Buffer, s string) {
	_ = xml.EscapeText(w, []byte(s))
}
