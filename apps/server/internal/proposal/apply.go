package proposal

import (
	"bytes"
	"encoding/json"
	"slices"
)

type parsedPart struct {
	Part
	key Key
}

func parseParts(parts []Part) ([]parsedPart, error) {
	out := make([]parsedPart, len(parts))
	for i, part := range parts {
		key, err := ParseKey(part.Key)
		if err != nil {
			return nil, err
		}
		out[i] = parsedPart{Part: part, key: key}
	}
	return out, nil
}

func Apply(stored Snapshot, parts []Part) (Snapshot, error) {
	parsed, err := parseParts(parts)
	if err != nil {
		return Snapshot{}, err
	}
	values, err := ReadValues(stored)
	if err != nil {
		return Snapshot{}, err
	}
	built, err := applyParts(values, parsed, nil)
	if err != nil {
		return Snapshot{}, err
	}
	return built.values.snapshot()
}

type built struct {
	values  *Values
	applied map[string]bool
}

func applyParts(stored *Values, parts []parsedPart, skip map[string]bool) (built, error) {
	values, err := stored.clone()
	if err != nil {
		return built{}, err
	}
	var open, left []parsedPart
	for _, part := range parts {
		state := stored.State(part.key, part.Part)
		switch {
		case state == StateOpen && !skip[part.Key]:
			open = append(open, part)
		case state != StateDone:
			left = append(left, part)
		}
	}
	slices.SortStableFunc(open, func(a, b parsedPart) int { return applyRank(a) - applyRank(b) })
	applied := make(map[string]bool, len(open))
	for _, part := range open {
		if part.key.isOrder() {
			continue
		}
		if err = values.set(part.key, part.Result); err != nil {
			return built{}, err
		}
	}
	blocked, err := values.blockedOrders(open, left)
	if err != nil {
		return built{}, err
	}
	if err = values.placeEntries(open, blocked); err != nil {
		return built{}, err
	}
	if err = values.placeSections(parts, open, blocked); err != nil {
		return built{}, err
	}
	for _, part := range open {
		value, held := values.Value(part.key)
		applied[part.Key] = !blocked[part.Key] && held && bytes.Equal(value, part.Result)
	}
	return built{values: values, applied: applied}, nil
}

func (v *Values) blockedOrders(open, left []parsedPart) (map[string]bool, error) {
	blocked := map[string]bool{}
	for _, order := range open {
		if !order.key.isOrder() {
			continue
		}
		named, err := orderedNames(order.Result)
		if err != nil {
			return nil, err
		}
		for _, part := range left {
			var name string
			var present bool
			switch {
			case order.key.Kind == KindStructure && part.key.Kind == KindSection:
				name, present = part.key.Section, v.object("content", part.key.Section) != nil
			case order.key.Kind == KindEntryOrder && part.key.Kind == KindEntry && part.key.Section == order.key.Section:
				name, present = part.key.Entry, v.entry(part.key.Section, part.key.Entry) != nil
			default:
				continue
			}
			if slices.Contains(named, name) != present {
				blocked[order.Key] = true
			}
		}
	}
	return blocked, nil
}

func orderedNames(raw json.RawMessage) ([]string, error) {
	value, err := decodeValue(raw)
	if err != nil {
		return nil, err
	}
	if columns, ok := value.(map[string]any); ok {
		return slices.Concat(stringsOf(columns["main"]), stringsOf(columns["sidebar"])), nil
	}
	return stringsOf(value), nil
}

func applyRank(part parsedPart) int {
	removed := part.Result == nil
	switch part.key.Kind {
	case KindSection:
		if removed {
			return 0
		}
		return 1
	case KindEntry:
		if removed {
			return 2
		}
		return 3
	case KindCustomization:
		if containerOf(part.key.Field) == "" {
			return 5
		}
		return 6
	default:
		return 4
	}
}

func (v *Values) clone() (*Values, error) {
	raw, err := encode(v.doc)
	if err != nil {
		return nil, err
	}
	out := &Values{title: v.title, lng: v.lng}
	if err = json.Unmarshal(raw, &out.doc); err != nil {
		return nil, errPartValue
	}
	return out, nil
}

func (v *Values) set(key Key, raw json.RawMessage) error {
	var value any
	if raw != nil {
		var err error
		if value, err = decodeValue(raw); err != nil {
			return err
		}
	}
	switch key.Kind {
	case KindTitle:
		title, ok := value.(string)
		if !ok {
			return errPartValue
		}
		v.title = title
	case KindLanguage:
		if value == nil {
			v.lng = nil
			return nil
		}
		tag, ok := value.(string)
		if !ok {
			return errPartValue
		}
		v.lng = &tag
	case KindFullName, KindHeadline, KindDetails:
		put(v.object("personalDetails"), string(key.Kind), value)
	case KindPhoto:
		if value != nil {
			return errPartValue
		}
		put(v.object("personalDetails"), "photo", nil)
	case KindPhotoCrop:
		crop, ok := value.(map[string]any)
		if !ok || crop["object"] != v.photoDigest() {
			return errPartValue
		}
		put(v.object("personalDetails", "photo"), "crop", crop["crop"])
	case KindCustomization:
		parent, name := v.customization(key.Field)
		put(parent, name, value)
	case KindSection:
		put(v.object("content"), key.Section, value)
	default:
		return v.setInSection(key, value)
	}
	return nil
}

func (v *Values) setInSection(key Key, value any) error {
	section := v.object("content", key.Section)
	switch key.Kind {
	case KindSectionName:
		put(section, "displayName", value)
	case KindSectionIcon:
		put(section, "iconKey", value)
	case KindEntry:
		if section == nil {
			return nil
		}
		entries := slices.DeleteFunc(slices.Clone(v.entries(key.Section)), func(item any) bool {
			entry, ok := item.(map[string]any)
			return ok && entry["id"] == key.Entry
		})
		if value != nil {
			entries = append(entries, value)
		}
		section["entries"] = entries
	case KindEntryField:
		put(v.entry(key.Section, key.Entry), key.Field, value)
	default:
		return ErrInvalidKey
	}
	return nil
}

func put(node map[string]any, name string, value any) {
	switch {
	case node == nil:
	case value == nil:
		delete(node, name)
	default:
		node[name] = value
	}
}

func (v *Values) placeEntries(open []parsedPart, blocked map[string]bool) error {
	for _, part := range open {
		section := v.object("content", part.key.Section)
		if part.key.Kind != KindEntryOrder || blocked[part.Key] || section == nil {
			continue
		}
		value, err := decodeValue(part.Result)
		if err != nil {
			return err
		}
		order := stringsOf(value)
		entries := slices.Clone(v.entries(part.key.Section))
		slices.SortStableFunc(entries, func(a, b any) int {
			return position(order, entryIDOf(a)) - position(order, entryIDOf(b))
		})
		section["entries"] = entries
	}
	return nil
}

func (v *Values) placeSections(parts, open []parsedPart, blocked map[string]bool) error {
	main, sidebar := v.column("main"), v.column("sidebar")
	var wantMain, wantSidebar []string
	for _, part := range parts {
		if part.key.Kind != KindStructure {
			continue
		}
		value, err := decodeValue(part.Result)
		if err != nil {
			return err
		}
		columns, ok := value.(map[string]any)
		if !ok {
			return errPartValue
		}
		wantMain, wantSidebar = stringsOf(columns["main"]), stringsOf(columns["sidebar"])
	}
	taken := slices.ContainsFunc(open, func(part parsedPart) bool {
		return part.key.Kind == KindStructure && !blocked[part.Key]
	})
	if taken {
		main, sidebar = wantMain, wantSidebar
	}
	content := v.object("content")
	missing := func(section string) bool { _, ok := content[section]; return !ok }
	main = slices.DeleteFunc(slices.Clone(main), missing)
	sidebar = slices.DeleteFunc(slices.Clone(sidebar), missing)
	for _, section := range unionKeys(content, nil) {
		if slices.Contains(main, section) || slices.Contains(sidebar, section) {
			continue
		}
		if slices.Contains(wantSidebar, section) {
			sidebar = append(sidebar, section)
		} else {
			main = append(main, section)
		}
	}
	layout := v.object("customization", "layout")
	if layout == nil {
		return errPartValue
	}
	layout["sections"] = structureValue(main, sidebar)
	return nil
}

func entryIDOf(item any) string {
	entry, ok := item.(map[string]any)
	if !ok {
		return ""
	}
	id, ok := entry["id"].(string)
	if !ok {
		return ""
	}
	return id
}

func position(order []string, id string) int {
	if i := slices.Index(order, id); i >= 0 {
		return i
	}
	return len(order)
}
