package proposal

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	schema "danny.vn/aboutme/packages/schema/gen/go"
)

func TestParseKeyRoundTrip(t *testing.T) {
	t.Parallel()
	keys := []string{
		"metadata:title", "metadata:lng", "personal:fullName", "personal:headline", "personal:details",
		"photo:object", "photo:crop", "structure", "section:work", "section:" + customKey,
		"section:work:displayName", "section:work:iconKey", "section:work:entryOrder",
		"entry:work:" + workOne, "entry:work:" + strings.ToUpper(workOne), "entry:project:" + linkedOne + ":projectId",
		"customization:header", "customization:spacing.pageMargin",
	}
	for _, path := range CustomizationPaths() {
		keys = append(keys, "customization:"+path)
	}
	for _, raw := range keys {
		key, err := ParseKey(raw)
		if err != nil || key.String() != raw {
			t.Errorf("ParseKey(%q) = %+v, %v", raw, key, err)
		}
	}
}

func TestParseKeyRejectsOpenInput(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{
		"", ":", "metadata", "metadata:", "metadata:slug", "metadata:title:x", "personal:photo", "photo:key", "structure:main",
		"section", "section:", "section:Work", "section:work ", "section:work\n", "section:../work", "section:work:entries",
		"section:work:sectionType", "section:work:displayName:x", "section:" + strings.Repeat("a", 37), "section:work::",
		"entry:work", "entry:work:", "entry:work:1", "entry:work:" + workOne + ":", "entry:work:" + workOne + ":id",
		"entry:work:" + workOne + ":text:x", "entry:work:" + workOne + ":__proto__", "entry::" + workOne,
		"entry:work:" + workOne + "\x00", "customization", "customization:", "customization:layout.sections",
		"customization:layout", "customization:colors", "customization:font.family.x", "customization:schemaVersion",
	} {
		if key, err := ParseKey(raw); !errors.Is(err, ErrInvalidKey) {
			t.Errorf("ParseKey(%q) = %+v, %v, want ErrInvalidKey", raw, key, err)
		}
	}
}

func FuzzParseKey(f *testing.F) {
	f.Add("entry:work:" + workOne + ":jobTitle")
	f.Add("section:" + customKey + ":entryOrder")
	f.Fuzz(func(t *testing.T, raw string) {
		if key, err := ParseKey(raw); err == nil && key.String() != raw {
			t.Fatalf("ParseKey(%q) reads as %q", raw, key.String())
		}
	})
}

func TestEntryFieldsMatchSchema(t *testing.T) {
	t.Parallel()
	for name, fields := range schemaEntryFields(t) {
		if got := entryFields[schema.SectionType(name)]; !slices.Equal(got, fields) {
			t.Errorf("%s fields = %v, want %v", name, got, fields)
		}
	}
}

func schemaEntryFields(t *testing.T) map[string][]string {
	t.Helper()
	type properties map[string]json.RawMessage
	var root struct {
		Defs map[string]struct {
			Properties properties `json:"properties"`
			AllOf      []struct {
				Properties properties `json:"properties"`
			} `json:"allOf"`
			Enum []string `json:"enum"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(schema.RawSchema, &root); err != nil {
		t.Fatal(err)
	}
	types := root.Defs["sectionType"].Enum
	if len(types) != len(entryFields) {
		t.Fatalf("schema has section types %v, package lists %d", types, len(entryFields))
	}
	out := map[string][]string{}
	for _, name := range types {
		var fields []string
		for field := range root.Defs["entryBase"].Properties {
			fields = append(fields, field)
		}
		definition := root.Defs[name+"Entry"]
		for field := range definition.Properties {
			fields = append(fields, field)
		}
		for _, part := range definition.AllOf {
			for field := range part.Properties {
				fields = append(fields, field)
			}
		}
		fields = slices.DeleteFunc(fields, func(field string) bool { return field == "id" })
		slices.Sort(fields)
		out[name] = slices.Compact(fields)
	}
	return out
}
