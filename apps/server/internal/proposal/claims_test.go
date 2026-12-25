package proposal

import (
	"encoding/json"
	"testing"
)

func TestStoredTextSizeCountsJSONBSeparators(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]int{
		``:                    0,
		`{}`:                  2,
		`{"a":1,"b":[1,2]}`:   17 + 4,
		`{"a":"x:,\"y:,"}`:    16 + 1,
		`{"a\\":"b","c":"d"}`: 19 + 3,
	} {
		if got := storedTextSize(json.RawMessage(raw)); got != want {
			t.Errorf("storedTextSize(%s) = %d, want %d", raw, got, want)
		}
	}
}

func TestKeptClaimsDropsTheClaimsOfClosedParts(t *testing.T) {
	t.Parallel()
	raw := json.RawMessage(`{"sequence":"4","claims":[{"part":"title","line":"a"},{"part":"personal:headline","line":"b"}]}`)
	kept := []Change{{Parts: []Part{{Key: "personal:headline"}}}}
	got, err := keptClaims(raw, kept)
	if err != nil || string(got) != `{"sequence":"4","claims":[{"part":"personal:headline","line":"b"}]}` {
		t.Fatalf("kept = %s, %v", got, err)
	}
	if got, err = keptClaims(nil, kept); err != nil || got != nil {
		t.Fatalf("no record = %s, %v", got, err)
	}
}
