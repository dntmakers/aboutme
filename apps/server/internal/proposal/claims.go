package proposal

import (
	"encoding/json"
	"fmt"
	"slices"
)

func storedTextSize(raw json.RawMessage) int {
	size, quoted, escaped := len(raw), false, false
	for _, b := range raw {
		switch {
		case escaped:
			escaped = false
		case quoted && b == '\\':
			escaped = true
		case b == '"':
			quoted = !quoted
		case !quoted && (b == ':' || b == ','):
			size++
		}
	}
	return size
}

func keptClaims(raw json.RawMessage, kept []Change) (json.RawMessage, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var held struct {
		Sequence string            `json:"sequence"`
		Claims   []json.RawMessage `json:"claims"`
	}
	if err := json.Unmarshal(raw, &held); err != nil {
		return nil, fmt.Errorf("proposal: read claims: %w", err)
	}
	var keys []string
	for _, change := range kept {
		keys = append(keys, change.Keys()...)
	}
	claims := []json.RawMessage{}
	for _, claim := range held.Claims {
		var owner struct {
			Part string `json:"part"`
		}
		if err := json.Unmarshal(claim, &owner); err != nil {
			return nil, fmt.Errorf("proposal: read claim: %w", err)
		}
		if slices.Contains(keys, owner.Part) {
			claims = append(claims, claim)
		}
	}
	held.Claims = claims
	return encode(held)
}
