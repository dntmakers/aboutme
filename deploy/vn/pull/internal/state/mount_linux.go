package state

import (
	"bufio"
	"os"
	"strings"
)

func mounted(path string) (found bool, err error) {
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return false, err
	}
	defer closeInto(&err, f)
	// Linux escapes these four bytes in mountinfo paths (proc_pid_mountinfo(5)).
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 1<<20)
	for lines.Scan() {
		fields := strings.Fields(lines.Text())
		if len(fields) > 4 && unescape.Replace(fields[4]) == path {
			found = true
		}
	}
	return found, lines.Err()
}
