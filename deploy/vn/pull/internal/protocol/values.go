package protocol

import (
	"cmp"
	"net/netip"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type (
	Hash     string
	SHA      string
	UUID     string
	Tag      string
	Time     string
	IPv4     string
	FileMode string
	ID       uint64
)

const timeLayout = "2006-01-02T15:04:05Z"

var (
	uuidPattern = regexp.MustCompile(`\A[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\z`)
	modePattern = regexp.MustCompile(`\A[0-7]{4}\z`)
)

func (h Hash) Validate() error {
	digits, ok := strings.CutPrefix(string(h), "sha256:")
	return require(ok && lowerHex(digits, 64), "hash")
}
func (s SHA) Validate() error  { return require(lowerHex(string(s), 40), "commit") }
func (u UUID) Validate() error { return require(uuidPattern.MatchString(string(u)), "uuid") }
func (t Tag) Validate() error {
	_, ok := t.components()
	return require(ok, "tag")
}
func (m FileMode) Validate() error { return require(modePattern.MatchString(string(m)), "mode") }
func (i ID) Validate() error       { return require(i > 0 && i <= MaxInteger, "id") }

func lowerHex(s string, length int) bool {
	other := func(r rune) bool { return (r < '0' || r > '9') && (r < 'a' || r > 'f') }
	return len(s) == length && !strings.ContainsFunc(s, other)
}

func (t Tag) Compare(other Tag) int {
	a, aOK := t.components()
	b, bOK := other.components()
	if !aOK || !bOK {
		return boolRank(aOK) - boolRank(bOK)
	}
	return slices.Compare(a[:], b[:])
}

func boolRank(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

func (t Tag) components() (out [3]int, ok bool) {
	rest, ok := strings.CutPrefix(string(t), "v")
	if !ok {
		return out, false
	}
	for i := range out {
		part := rest
		if i < len(out)-1 {
			if part, rest, ok = strings.Cut(rest, "."); !ok {
				return out, false
			}
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n > 999 || strconv.Itoa(n) != part {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

func NewTime(t time.Time) Time { return Time(t.UTC().Format(timeLayout)) }

func (t Time) Validate() error {
	_, err := t.Instant()
	return err
}

func (t Time) Instant() (time.Time, error) {
	parsed, err := time.Parse(timeLayout, string(t))
	if err != nil || parsed.Format(timeLayout) != string(t) {
		return time.Time{}, invalid("time")
	}
	return parsed, nil
}

func (a IPv4) Validate() error {
	parsed, err := netip.ParseAddr(string(a))
	if err != nil || !parsed.Is4() || parsed.String() != string(a) {
		return invalid("ipv4")
	}
	for _, reserved := range []string{
		"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16",
		"172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "192.168.0.0/16",
		"198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/3",
	} {
		prefix, prefixErr := netip.ParsePrefix(reserved)
		if prefixErr != nil || prefix.Contains(parsed) {
			return invalid("ipv4")
		}
	}
	return nil
}

func absolutePath(p string) error {
	return cmp.Or(texts(p), require(path.IsAbs(p) && path.Clean(p) == p, "absolute path"))
}

func relativePath(p string) error {
	inside := p != "." && p != ".." && !path.IsAbs(p) && !strings.HasPrefix(p, "../")
	return cmp.Or(texts(p), require(inside && path.Clean(p) == p, "relative path"))
}
