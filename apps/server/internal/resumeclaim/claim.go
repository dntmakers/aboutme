package resumeclaim

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

const (
	ReasonAchievement = "achievement"
	ReasonNumber      = "number"
	ReasonFact        = "fact"
)

type Claim struct {
	Part    string   `json:"part"`
	Field   string   `json:"field"`
	Key     string   `json:"key"`
	Line    string   `json:"line"`
	Reasons []string `json:"reasons"`
	Numbers []string `json:"numbers"`
	Source  *Source  `json:"source"`

	owner string
}

type Item struct {
	Field   string   `json:"field"`
	Line    string   `json:"line"`
	Reasons []string `json:"reasons"`
	Numbers []string `json:"numbers"`
	Source  *Source  `json:"source"`
}

type Portable struct {
	Part string `json:"part"`
	Item
}

type record struct {
	Sequence int64   `json:"sequence,string"`
	Claims   []Claim `json:"claims"`
}

type identity struct{ part, key string }

func (c Claim) identity() identity { return identity{c.Part, c.Key} }

func (c Claim) item() Item {
	return Item{Field: c.Field, Line: c.Line, Reasons: c.Reasons, Numbers: c.Numbers, Source: c.Source}
}

func Items(claims []Claim, parts []string) []Item {
	out := []Item{}
	for _, claim := range claims {
		if slices.Contains(parts, claim.Part) {
			out = append(out, claim.item())
		}
	}
	return out
}

func Portables(claims []Claim, parts []string) []Portable {
	out := []Portable{}
	for _, claim := range claims {
		if slices.Contains(parts, claim.Part) {
			out = append(out, Portable{Part: claim.Part, Item: claim.item()})
		}
	}
	return out
}

func newClaim(part, field, identifying, line string, reasons, numbers []string) Claim {
	sum := sha256.Sum256([]byte(field + "\x00" + normalize(identifying)))
	if numbers == nil {
		numbers = []string{}
	}
	return Claim{
		Part: part, Field: field, Key: hex.EncodeToString(sum[:16]), Line: cut(line), Reasons: reasons, Numbers: numbers,
	}
}

func Encode(claims []Claim, sequence int64) (json.RawMessage, error) {
	if claims == nil {
		claims = []Claim{}
	}
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(record{Sequence: sequence, Claims: claims}); err != nil {
		return nil, fmt.Errorf("resume claim: encode: %w", err)
	}
	return bytes.TrimSuffix(out.Bytes(), []byte{'\n'}), nil
}

func decode(raw json.RawMessage) (record, bool) {
	var out record
	if len(raw) == 0 || json.Unmarshal(raw, &out) != nil {
		return record{}, false
	}
	return out, true
}

func byIdentity(claims []Claim) map[identity]Claim {
	out := make(map[identity]Claim, len(claims))
	for _, claim := range claims {
		out[claim.identity()] = claim
	}
	return out
}

func ordered(claims []Claim) []Claim {
	seen := make(map[identity]bool, len(claims))
	out := make([]Claim, 0, len(claims))
	for _, claim := range claims {
		if !seen[claim.identity()] {
			seen[claim.identity()] = true
			out = append(out, claim)
		}
	}
	slices.SortStableFunc(out, func(a, b Claim) int { return strings.Compare(a.Part, b.Part) })
	return out
}
