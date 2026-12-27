package proposal

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
)

func TestPartStates(t *testing.T) {
	t.Parallel()
	values := mustValues(t, baseSnapshot(t))
	field := "entry:work:" + workOne + ":"
	for _, tc := range []struct {
		name, key    string
		base, result any
		want         PartState
	}{
		{"open", field + "jobTitle", "Engineer", "Lead", StateOpen},
		{"done", field + "jobTitle", "Junior", "Engineer", StateDone},
		{"moved", field + "jobTitle", "Junior", "Lead", StateMoved},
		{"absent base", field + "city", nil, "Hanoi", StateOpen},
		{"absent result", field + "city", "Hanoi", nil, StateDone},
		{"empty is not absent", field + "city", "", nil, StateDone},
		{"gone entry equals no absence", "entry:work:" + newEntry + ":city", nil, "Hanoi", StateMoved},
		{"absent entry in a held section", "entry:work:" + newEntry, nil, map[string]any{"id": newEntry}, StateOpen},
		{"gone section", "entry:language:" + newEntry, nil, map[string]any{"id": newEntry}, StateMoved},
		{"field of another type", field + "projectId", nil, "x", StateMoved},
		{"gone container", "customization:header.align", nil, "left", StateMoved},
		{"absent container", "customization:header", nil, map[string]any{}, StateOpen},
		{"absent optional path", "customization:colors.accent", nil, "#111111", StateOpen},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, err := ParseKey(tc.key)
			if err != nil {
				t.Fatal(err)
			}
			part := Part{Key: tc.key}
			if tc.base != nil {
				part.Base = rawValue(t, tc.base)
			}
			if tc.result != nil {
				part.Result = rawValue(t, tc.result)
			}
			if got := values.State(key, part); got != tc.want {
				t.Fatalf("state = %s, want %s", got, tc.want)
			}
		})
	}
	bare := mustValues(t, change(t, baseSnapshot(t), func(v *Values) { delete(v.object("personalDetails"), "photo") }))
	if got := bare.State(Key{Kind: KindPhotoCrop}, Part{Key: "photo:crop"}); got != StateMoved {
		t.Fatalf("crop without a photo = %s, want moved", got)
	}
}

func TestEvaluateMarksASanitizerChangeStale(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(workOne, "description", "<p>kept</p><b>dropped</b>"))
	f.tool(setField(workTwo, "city", "Hanoi"))
	f.wantStale(false, false)
	stricter := func(doc schema.Resume) schema.Resume {
		next := change(t, Snapshot{Doc: doc}, func(v *Values) {
			if text, ok := v.entry("work", workOne)["description"].(string); ok {
				v.entry("work", workOne)["description"] = strings.ReplaceAll(text, "<b>dropped</b>", "")
			}
		})
		return next.Doc
	}
	evaluation, err := Evaluate(f.stored, f.changes, nil, stricter)
	if err != nil || !evaluation.Changes[0].Stale || evaluation.Changes[1].Stale {
		t.Fatalf("states = %+v, error = %v", evaluation.Changes, err)
	}
}

func TestApplyThenAllDone(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(insertEntry("work", 1, map[string]any{"id": newEntry}))
	f.tool(setField(workTwo, "city", "Hue"))
	f.owner(setField(workTwo, "city", "Hue"))
	f.accept(1)
	parts := f.changes[0].Parts
	for _, partial := range [][]Part{parts[1:], {{Key: parts[0].Key, Base: rawValue(t, "x"), Result: parts[0].Result}}} {
		next, err := Apply(f.stored, partial)
		if err != nil {
			t.Fatal(err)
		}
		if done, doneErr := AllDone(next, partial); done || doneErr != nil {
			t.Fatalf("an incomplete selection counts as stored: %v", doneErr)
		}
	}
	if _, err := Apply(f.stored, []Part{{Key: "structure:main"}}); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("an unknown key gave %v", err)
	}
	if _, err := Apply(f.stored, []Part{{Key: "metadata:title", Base: rawValue(t, "Resume"), Result: rawValue(t, 4)}}); err == nil {
		t.Fatal("a number became the title")
	}
}

func TestSelect(t *testing.T) {
	t.Parallel()
	a, b := uuid.New(), uuid.New()
	current := []Decidable{{Change: Change{ID: a, Sequence: 2}}, {Change: Change{ID: b, Sequence: 5}}}
	for _, tc := range []struct {
		name      string
		decisions []Decision
		want      int
	}{
		{"one", []Decision{{ID: b, Sequence: 5}}, 1},
		{"all", []Decision{{ID: b, Sequence: 5}, {ID: a, Sequence: 2}}, 2},
		{"older number", []Decision{{ID: a, Sequence: 1}}, -1},
		{"newer number", []Decision{{ID: a, Sequence: 3}}, -1},
		{"unknown", []Decision{{ID: uuid.New(), Sequence: 2}}, -1},
		{"one good and one changed", []Decision{{ID: a, Sequence: 2}, {ID: b, Sequence: 4}}, -1},
		{"repeated", []Decision{{ID: a, Sequence: 2}, {ID: a, Sequence: 2}}, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Select(current, tc.decisions)
			if tc.want < 0 {
				if !errors.Is(err, ErrChanged) || got != nil {
					t.Fatalf("Select = %v, %v, want ErrChanged", got, err)
				}
				return
			}
			if err != nil || len(got) != tc.want {
				t.Fatalf("Select = %v, %v", got, err)
			}
		})
	}
}

func TestLimits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name          string
		changes, size int
		others        int64
		over          bool
	}{
		{"at every limit", 200, 1_048_576, 3_145_728, false},
		{"one change more", 201, 1, 0, true},
		{"one byte more in the proposal", 1, 1_048_577, 0, true},
		{"one byte more in the account", 1, 1_048_576, 3_145_729, true},
	} {
		if err := CheckLimits(tc.changes, tc.size, tc.others); errors.Is(err, ErrLimit) != tc.over {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

func TestSizeCountsCanonicalBytes(t *testing.T) {
	t.Parallel()
	parts := []Part{{Key: "metadata:title", Base: rawValue(t, "a"), Result: rawValue(t, "<é&>")}}
	want := len(`{"parts":[{"key":"metadata:title","base":"a","result":"<é&>"}],"projects":[]}`)
	if got, err := Size([]Change{{Parts: parts}, {Parts: parts}}); err != nil || got != 2*want {
		t.Fatalf("Size = %d, %v, want %d", got, err, 2*want)
	}
	pinned, err := Size([]Change{{Parts: parts, Projects: []Pin{PinOf(libraryProject(libraryOne, 1))}}})
	if err != nil || pinned <= want {
		t.Fatalf("a pin adds no bytes: %d, %v", pinned, err)
	}
}

func TestStoredChangeRoundTrip(t *testing.T) {
	t.Parallel()
	f := newFlow(t)
	f.tool(setField(linkedOne, "description", "a < b & c"))
	parts, projects := rawValue(t, f.changes[0].Parts), rawValue(t, f.changes[0].Projects)
	if !strings.Contains(string(projects), `"revision":"1"`) || strings.Contains(string(parts), `\u003c`) {
		t.Fatalf("stored values: %s %s", parts, projects)
	}
	reordered := json.RawMessage(`[{"base":{"y": 1.0, "x": "<"}, "key":"photo:crop", "result":[ 1e1 ]}]`)
	decoded := decodeChange(store.ResumeProposalChange{Parts: reordered, Projects: projects})
	if decoded.Unreadable || string(decoded.Parts[0].Base) != `{"x":"<","y":1}` || string(decoded.Parts[0].Result) != `[10]` {
		t.Fatalf("decoded = %+v", decoded)
	}
	if size, sizeErr := Size([]Change{{Parts: f.changes[0].Parts, Projects: decoded.Projects}}); sizeErr != nil || size != mustSize(t, f.changes) {
		t.Fatalf("size after storage = %d, %v", size, sizeErr)
	}
	for _, invalid := range []string{`[{"key":"metadata:title","base":null}]`, `{`, `[{"key":"metadata:title","result":"a","base":}]`} {
		held := decodeChange(store.ResumeProposalChange{PartKeys: []string{"metadata:title"}, Parts: json.RawMessage(invalid), Projects: json.RawMessage(`[]`)})
		if !held.Unreadable || !slices.Equal(held.Keys(), []string{"metadata:title"}) {
			t.Errorf("decodeChange(%s) = %+v", invalid, held)
		}
	}
}

func mustSize(t *testing.T, changes []Change) int {
	t.Helper()
	size, err := Size(changes)
	if err != nil {
		t.Fatal(err)
	}
	return size
}

func TestEffective(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ flag, live, enabled, want bool }{
		{true, true, true, true}, {false, true, true, false}, {true, false, true, false}, {true, true, false, false},
	} {
		if got := Effective(tc.flag, resume.Resume{Live: tc.live, ReviewEnabled: tc.enabled}); got != tc.want {
			t.Errorf("Effective(%+v) = %t", tc, got)
		}
	}
}
