package converge

import (
	"errors"
	"testing"
)

const unchangedRecap = `localhost                  : ok=1    changed=0    unreachable=0    failed=0    skipped=0    rescued=0    ignored=0   `

func playOutput(lines ...string) []byte {
	out := "PLAY [Converge the static host files] ****\n\nTASK [copy] ****\nok: [localhost]\n\nPLAY RECAP *****\n"
	for _, line := range lines {
		out += line + "\n"
	}
	return []byte(out + "\n")
}

func TestParseRecap(t *testing.T) {
	changed := `localhost                  : ok=1    changed=2    unreachable=0    failed=0    skipped=0    rescued=0    ignored=0`
	got, err := parseRecap(playOutput(unchangedRecap))
	if err != nil || got != 0 {
		t.Fatalf("unchanged = %d, %v", got, err)
	}
	if got, err = parseRecap(playOutput(changed)); err != nil || got != 2 {
		t.Fatalf("changed = %d, %v", got, err)
	}
	flushed := append(playOutput(unchangedRecap), "Starting Ansible Pull at 2026-12-26 19:51:09\n/opt/bin/ansible-pull --full\n"...)
	if got, err = parseRecap(flushed); err != nil || got != 0 {
		t.Fatalf("with the lines ansible-pull flushes last = %d, %v", got, err)
	}
	for name, out := range map[string][]byte{
		"no recap":     []byte("ok: [localhost]\n"),
		"empty recap":  playOutput(),
		"other host":   playOutput(`other : ok=1 changed=0 unreachable=0 failed=0`),
		"two hosts":    playOutput(unchangedRecap, `other : ok=1 changed=0 unreachable=0 failed=0`),
		"two lines":    playOutput(unchangedRecap, unchangedRecap),
		"two recaps":   append(playOutput(unchangedRecap), playOutput(unchangedRecap)...),
		"unreachable":  playOutput(`localhost : ok=1 changed=0 unreachable=1 failed=0`),
		"failed":       playOutput(`localhost : ok=1 changed=0 unreachable=0 failed=1`),
		"no field":     playOutput(`localhost : ok=1 changed=0 unreachable=0`),
		"outside":      []byte(unchangedRecap + "\n"),
		"huge counter": playOutput(`localhost : ok=1 changed=99999999999999999999 unreachable=0 failed=0`),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseRecap(out); !errors.Is(err, ErrRecap) {
				t.Errorf("error = %v, want ErrRecap", err)
			}
		})
	}
}
