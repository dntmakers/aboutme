package mcpapi

import (
	"bytes"
	"log"
	"log/slog"
	"strings"
	"testing"
)

func TestRefusedSourceReachesNoLog(t *testing.T) {
	var logged bytes.Buffer
	previous, output, flags := slog.Default(), log.Writer(), log.Flags()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer func() {
		slog.SetDefault(previous)
		log.SetOutput(output)
		log.SetFlags(flags)
	}()
	for _, name := range []string{"upsert_entry", "update_personal_details", "update_project"} {
		for _, source := range []string{
			`{"kind":"resume","note":"see https://refused-note.example"}`, `{"kind":"owner_statement","note":"refused-note"}`,
			`{"kind":"refused-note"}`, `{"kind":"resume","note":"Old CV","refused-note":true}`, `"refused-note"`,
		} {
			sourceCall(t, true, name, source)
		}
	}
	if strings.Contains(logged.String(), "refused-note") {
		t.Fatalf("a log line holds a refused source: %s", logged.String())
	}
}
