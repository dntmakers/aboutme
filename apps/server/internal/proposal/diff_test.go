package proposal

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	schema "danny.vn/aboutme/packages/schema/gen/go"
)

func wantDiff(t *testing.T, from, to Snapshot, want ...string) []Part {
	t.Helper()
	parts, err := Diff(from, to)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, len(parts))
	for i, part := range parts {
		got[i] = part.Key
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("diff = %v, want %v", got, want)
	}
	applied, err := Apply(from, parts)
	if err != nil {
		t.Fatal(err)
	}
	if canonicalSnapshot(t, applied) != canonicalSnapshot(t, to) {
		t.Fatalf("applying %v does not give the changed document", got)
	}
	return parts
}

func TestEveryEntryFieldIsOnePart(t *testing.T) {
	t.Parallel()
	samples := map[string]any{
		"isHidden": true, "level": 3, "dates": map[string]any{"start": map[string]any{"y": 2020}, "end": nil, "present": true},
		"date": map[string]any{"y": 2021, "m": 2}, "projectId": libraryTwo.String(),
	}
	for name, fields := range schemaEntryFields(t) {
		base := change(t, baseSnapshot(t), func(v *Values) {
			v.object("content")[customKey] = map[string]any{"sectionType": name, "entries": []any{map[string]any{"id": newEntry}}}
			setColumns(v, []string{"work", "project", customKey}, []string{"skill"})
		})
		for _, field := range fields {
			value, ok := samples[field]
			if !ok {
				value = "<b>changed & kept</b>"
			}
			key := "entry:" + customKey + ":" + newEntry + ":" + field
			set := change(t, base, setField(newEntry, field, value))
			wantDiff(t, base, set, key)
			wantDiff(t, set, base, key)
		}
	}
}

func TestEveryDocumentValueIsOnePart(t *testing.T) {
	t.Parallel()
	base := baseSnapshot(t)
	full := change(t, base, func(v *Values) {
		customization := v.object("customization")
		customization["header"] = object(t, `{"align":"left","detailsLayout":"inline","iconStyle":"none"}`)
		v.object("customization", "spacing")["pageMargin"] = object(t, `{"x":10,"y":11}`)
	})
	samples := map[string]any{
		"font.baseSizePx": 20, "layout.columns": 2, "heading.showRule": true, "spacing.sectionGap": 3.5, "spacing.entryGap": 4,
		"spacing.lineHeight": 1.75, "spacing.pageMargin.x": 12.25, "spacing.pageMargin.y": 13,
	}
	for _, path := range CustomizationPaths() {
		value, ok := samples[path]
		if !ok {
			value = "changed"
		}
		key := Key{Kind: KindCustomization, Field: path}
		wantDiff(t, full, change(t, full, func(v *Values) {
			parent, name := v.customization(path)
			parent[name] = value
		}), key.String())
	}
	for _, tc := range []struct {
		name string
		edit func(*Values)
		want []string
	}{
		{"title", func(v *Values) { v.title = "New" }, []string{"metadata:title"}},
		{"language", func(v *Values) { v.lng = new("vi") }, []string{"metadata:lng"}},
		{"language removed", func(v *Values) { v.lng = nil }, []string{"metadata:lng"}},
		{"language in another spelling", func(v *Values) { v.lng = new("EN") }, nil},
		{"full name removed", func(v *Values) { delete(v.object("personalDetails"), "fullName") }, []string{"personal:fullName"}},
		{"headline", func(v *Values) { v.object("personalDetails")["headline"] = "Hi" }, []string{"personal:headline"}},
		{"details removed", func(v *Values) { delete(v.object("personalDetails"), "details") }, []string{"personal:details"}},
		{"photo removed", func(v *Values) { delete(v.object("personalDetails"), "photo") }, []string{"photo:object"}},
		{"crop removed", func(v *Values) { delete(v.object("personalDetails", "photo"), "crop") }, []string{"photo:crop"}},
		{"section name removed", func(v *Values) { delete(v.object("content", "project"), "displayName") }, []string{"section:project:displayName"}},
		{"section icon", func(v *Values) { v.object("content", "work")["iconKey"] = "work" }, []string{"section:work:iconKey"}},
		{"entry order", reorder("work", workTwo, workOne), []string{"section:work:entryOrder"}},
		{"structure", func(v *Values) { setColumns(v, []string{"project", "work"}, []string{"skill"}) }, []string{"structure"}},
		{"entry inserted", insertEntry("work", 1, map[string]any{"id": newEntry}), []string{"entry:work:" + newEntry, "section:work:entryOrder"}},
		{"entry deleted", deleteEntry("work", workOne), []string{"entry:work:" + workOne, "section:work:entryOrder"}},
		{"section deleted", func(v *Values) {
			delete(v.object("content"), "work")
			setColumns(v, []string{"project"}, []string{"skill"})
		}, []string{"section:work", "structure"}},
		{"section type replaced", func(v *Values) {
			v.object("content")["skill"] = object(t, `{"sectionType":"language","entries":[{"id":"`+newEntry+`"}]}`)
		}, []string{"section:skill"}},
		{"header removed", func(v *Values) { delete(v.object("customization"), "header") }, []string{"customization:header"}},
		{"page margin removed", func(v *Values) { delete(v.object("customization", "spacing"), "pageMargin") }, []string{"customization:spacing.pageMargin"}},
		{"nothing", func(*Values) {}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next := change(t, full, tc.edit)
			parts := wantDiff(t, full, next, tc.want...)
			for _, part := range parts {
				if part.Base == nil && part.Result == nil || string(part.Base) == "null" || string(part.Result) == "null" {
					t.Fatalf("part %s holds no value or a null: %s -> %s", part.Key, part.Base, part.Result)
				}
			}
			if tc.name != "photo removed" {
				wantDiff(t, next, full, tc.want...)
			}
		})
	}
}

func TestDiffKeepsPhotoKeySecret(t *testing.T) {
	t.Parallel()
	base := baseSnapshot(t)
	for _, edit := range []func(*Values){
		func(v *Values) { delete(v.object("personalDetails"), "photo") },
		func(v *Values) { delete(v.object("personalDetails", "photo"), "crop") },
	} {
		parts, err := Diff(base, change(t, base, edit))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := json.Marshal(parts)
		if err != nil || strings.Contains(string(raw), "photo-0123") || strings.Contains(string(raw), "resumes/") {
			t.Fatalf("parts expose the object key: %s, %v", raw, err)
		}
	}
	_, err := Diff(base, change(t, base, func(v *Values) { v.object("personalDetails", "photo")["key"] = "other.jpg" }))
	if !errors.Is(err, ErrPhotoReplaced) {
		t.Fatalf("replaced photo error = %v, want ErrPhotoReplaced", err)
	}
	restored := []Part{{Key: "photo:object", Result: rawValue(t, "00")}}
	if _, err = Apply(change(t, base, func(v *Values) { delete(v.object("personalDetails"), "photo") }), restored); err == nil {
		t.Fatal("a part restored a photo object")
	}
}

func TestDiffAppliesOverFixtures(t *testing.T) {
	t.Parallel()
	read := func(name string) Snapshot {
		raw, err := os.ReadFile("../../../../packages/schema/fixtures/" + name)
		if err != nil {
			t.Fatal(err)
		}
		var doc schema.Resume
		if err = json.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		doc.PersonalDetails.Photo = nil
		return Snapshot{Title: name, Doc: doc}
	}
	names := []string{"minimal.json", "full.json", "vn-full.json", "draft-partial.json"}
	for _, from := range names {
		for _, to := range names {
			before, after := read(from), read(to)
			parts, err := Diff(before, after)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Apply(before, parts)
			if err != nil || canonicalSnapshot(t, got) != canonicalSnapshot(t, after) {
				t.Errorf("%s to %s does not round trip: %v", from, to, err)
			}
		}
	}
}

func TestDiffAppliesOverGeneratedDocuments(t *testing.T) {
	t.Parallel()
	for seed := range uint64(300) {
		random := newRandomEditor(rand.New(rand.NewPCG(seed, 1)), "a")
		before := change(t, baseSnapshot(t), random.edits(5))
		after := change(t, before, random.edits(8))
		parts, err := Diff(before, after)
		if err != nil {
			t.Fatal(err)
		}
		got, err := Apply(before, parts)
		if err != nil || canonicalSnapshot(t, got) != canonicalSnapshot(t, after) {
			t.Fatalf("seed %d does not round trip: %v", seed, err)
		}
		seen := map[string]bool{}
		for _, part := range parts {
			if seen[part.Key] {
				t.Fatalf("seed %d repeats %s", seed, part.Key)
			}
			seen[part.Key] = true
		}
	}
}
