package proposal

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"golang.org/x/text/language"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/resume"
)

type Snapshot struct {
	Title string
	Lng   *string
	Doc   schema.Resume
}

type Values struct {
	title string
	lng   *string
	doc   map[string]any
}

func ReadValues(snapshot Snapshot) (*Values, error) {
	raw, err := json.Marshal(snapshot.Doc)
	if err != nil {
		return nil, fmt.Errorf("proposal: encode document: %w", err)
	}
	values := &Values{title: snapshot.Title, lng: snapshot.Lng}
	if err = json.Unmarshal(raw, &values.doc); err != nil {
		return nil, fmt.Errorf("proposal: read document: %w", err)
	}
	return values, nil
}

func (v *Values) snapshot() (Snapshot, error) {
	raw, err := json.Marshal(v.doc)
	if err != nil {
		return Snapshot{}, fmt.Errorf("proposal: encode values: %w", err)
	}
	out := Snapshot{Title: v.title, Lng: v.lng}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&out.Doc); err != nil {
		return Snapshot{}, fmt.Errorf("proposal: decode values: %w", err)
	}
	return out, nil
}

func (v *Values) Value(key Key) (value json.RawMessage, held bool) {
	found, held := v.find(key)
	if !held || found == nil {
		return nil, held
	}
	raw, err := encode(found)
	if err != nil {
		return nil, false
	}
	return raw, true
}

func (v *Values) find(key Key) (value any, held bool) {
	switch key.Kind {
	case KindTitle:
		return v.title, true
	case KindLanguage:
		tag := resume.ProjectLanguage(v.lng)
		if tag == language.Und.String() {
			return nil, true
		}
		return tag, true
	case KindFullName, KindHeadline, KindDetails:
		return v.object("personalDetails")[string(key.Kind)], true
	case KindPhoto:
		if digest := v.photoDigest(); digest != "" {
			return digest, true
		}
		return nil, true
	case KindPhotoCrop:
		digest := v.photoDigest()
		if digest == "" {
			return nil, false
		}
		out := map[string]any{"object": digest}
		if crop, ok := v.object("personalDetails", "photo")["crop"]; ok {
			out["crop"] = crop
		}
		return out, true
	case KindStructure:
		return structureValue(v.column("main"), v.column("sidebar")), true
	case KindCustomization:
		parent, name := v.customization(key.Field)
		return parent[name], parent != nil
	case KindSection:
		return v.object("content")[key.Section], true
	default:
		return v.findInSection(key)
	}
}

func (v *Values) findInSection(key Key) (value any, held bool) {
	section := v.object("content", key.Section)
	if section == nil {
		return nil, false
	}
	switch key.Kind {
	case KindSectionName:
		return section["displayName"], true
	case KindSectionIcon:
		return section["iconKey"], true
	case KindEntryOrder:
		return anyStrings(v.entryIDs(key.Section)), true
	case KindEntry:
		if entry := v.entry(key.Section, key.Entry); entry != nil {
			return entry, true
		}
		return nil, true
	case KindEntryField:
		entry := v.entry(key.Section, key.Entry)
		if entry == nil || !slices.Contains(entryFields[v.sectionType(key.Section)], key.Field) {
			return nil, false
		}
		return entry[key.Field], true
	default:
		return nil, false
	}
}

func (v *Values) object(path ...string) map[string]any {
	node := v.doc
	for _, name := range path {
		next, ok := node[name].(map[string]any)
		if !ok {
			return nil
		}
		node = next
	}
	return node
}

func (v *Values) customization(path string) (parent map[string]any, name string) {
	segments := strings.Split(path, ".")
	last := len(segments) - 1
	return v.object(append([]string{"customization"}, segments[:last]...)...), segments[last]
}

func (v *Values) photoDigest() string {
	key, ok := v.object("personalDetails", "photo")["key"].(string)
	if !ok {
		return ""
	}
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

func (v *Values) sectionType(section string) schema.SectionType {
	name, ok := v.object("content", section)["sectionType"].(string)
	if !ok {
		return ""
	}
	return schema.SectionType(name)
}

func (v *Values) entries(section string) []any {
	entries, ok := v.object("content", section)["entries"].([]any)
	if !ok {
		return nil
	}
	return entries
}

func (v *Values) entryIDs(section string) []string {
	return entryIDsOf(v.entries(section))
}

func (v *Values) entry(section, id string) map[string]any {
	for _, item := range v.entries(section) {
		if entry, ok := item.(map[string]any); ok && entry["id"] == id {
			return entry
		}
	}
	return nil
}

func (v *Values) column(name string) []string {
	return stringsOf(v.object("customization", "layout", "sections")[name])
}

func (v *Values) hasContainer(path string) bool {
	parent, name := v.customization(path)
	_, ok := parent[name].(map[string]any)
	return ok
}

func structureValue(main, sidebar []string) map[string]any {
	return map[string]any{"main": anyStrings(main), "sidebar": anyStrings(sidebar)}
}

func entryIDsOf(entries []any) []string {
	ids := make([]string, 0, len(entries))
	for _, item := range entries {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if id, isString := entry["id"].(string); isString {
			ids = append(ids, id)
		}
	}
	return ids
}

func stringsOf(value any) []string {
	items, ok := value.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if text, isString := item.(string); isString {
			out = append(out, text)
		}
	}
	return out
}

func anyStrings(values []string) []any {
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = value
	}
	return out
}

func encode(value any) (json.RawMessage, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("proposal: encode value: %w", err)
	}
	return bytes.TrimSuffix(out.Bytes(), []byte{'\n'}), nil
}

var errPartValue = errors.New("proposal: invalid part value")

func decodeValue(raw json.RawMessage) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	var value any
	if err := decoder.Decode(&value); err != nil || value == nil {
		return nil, errPartValue
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errPartValue
	}
	return value, nil
}

func canonicalValue(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	value, err := decodeValue(raw)
	if err != nil {
		return nil, err
	}
	return encode(value)
}
