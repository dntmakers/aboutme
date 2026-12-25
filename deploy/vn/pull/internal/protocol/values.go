package protocol

import (
	"cmp"
	"net/netip"
	"path"
	"regexp"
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
	hashPattern = regexp.MustCompile(`\Asha256:[0-9a-f]{64}\z`)
	shaPattern  = regexp.MustCompile(`\A[0-9a-f]{40}\z`)
	uuidPattern = regexp.MustCompile(`\A[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\z`)
	tagPattern  = regexp.MustCompile(`\Av(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})\.(0|[1-9][0-9]{0,2})\z`)
	modePattern = regexp.MustCompile(`\A[0-7]{4}\z`)
)

func (h Hash) Validate() error     { return require(hashPattern.MatchString(string(h)), "hash") }
func (s SHA) Validate() error      { return require(shaPattern.MatchString(string(s)), "commit") }
func (u UUID) Validate() error     { return require(uuidPattern.MatchString(string(u)), "uuid") }
func (t Tag) Validate() error      { return require(tagPattern.MatchString(string(t)), "tag") }
func (m FileMode) Validate() error { return require(modePattern.MatchString(string(m)), "mode") }
func (i ID) Validate() error       { return require(i > 0 && i <= MaxInteger, "id") }

func (t Tag) Compare(other Tag) int {
	a, b := t.components(), other.components()
	return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]), cmp.Compare(a[2], b[2]))
}

func (t Tag) components() [3]int {
	invalidTag := [3]int{-1, -1, -1}
	match := tagPattern.FindStringSubmatch(string(t))
	if match == nil {
		return invalidTag
	}
	var out [3]int
	for i := range out {
		n, err := strconv.Atoi(match[i+1])
		if err != nil {
			return invalidTag
		}
		out[i] = n
	}
	return out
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
