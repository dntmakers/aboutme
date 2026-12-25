package proposal

import (
	"bytes"
	"errors"
	"maps"
	"slices"
	"strings"
)

var ErrPhotoReplaced = errors.New("proposal: a replaced photo is not a part")

func Diff(stored, next Snapshot) ([]Part, error) {
	before, err := ReadValues(stored)
	if err != nil {
		return nil, err
	}
	after, err := ReadValues(next)
	if err != nil {
		return nil, err
	}
	return diffValues(before, after)
}

func diffValues(before, after *Values) ([]Part, error) {
	d := differ{before: before, after: after}
	for _, kind := range []Kind{KindTitle, KindLanguage, KindFullName, KindHeadline, KindDetails} {
		d.compare(Key{Kind: kind})
	}
	if err := d.photo(); err != nil {
		return nil, err
	}
	for _, section := range unionKeys(before.object("content"), after.object("content")) {
		d.section(section)
	}
	d.compare(Key{Kind: KindStructure})
	d.customization()
	return d.parts, nil
}

type differ struct {
	before, after *Values
	parts         []Part
}

func (d *differ) compare(key Key) {
	base, _ := d.before.Value(key)
	result, _ := d.after.Value(key)
	if !bytes.Equal(base, result) {
		d.parts = append(d.parts, Part{Key: key.String(), Base: base, Result: result})
	}
}

func (d *differ) photo() error {
	before, after := d.before.photoDigest(), d.after.photoDigest()
	switch {
	case before == after && before != "":
		d.compare(Key{Kind: KindPhotoCrop})
	case before != "" && after != "":
		return ErrPhotoReplaced
	default:
		d.compare(Key{Kind: KindPhoto})
	}
	return nil
}

func (d *differ) section(section string) {
	before, after := d.before.sectionType(section), d.after.sectionType(section)
	if before != after {
		d.compare(Key{Kind: KindSection, Section: section})
		return
	}
	d.compare(Key{Kind: KindSectionName, Section: section})
	d.compare(Key{Kind: KindSectionIcon, Section: section})
	ids := slices.Concat(d.before.entryIDs(section), d.after.entryIDs(section))
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		if d.before.entry(section, id) == nil || d.after.entry(section, id) == nil {
			d.compare(Key{Kind: KindEntry, Section: section, Entry: id})
			continue
		}
		for _, field := range entryFields[before] {
			d.compare(Key{Kind: KindEntryField, Section: section, Entry: id, Field: field})
		}
	}
	d.compare(Key{Kind: KindEntryOrder, Section: section})
}

func (d *differ) customization() {
	for _, container := range customizationContainers {
		if d.before.hasContainer(container) != d.after.hasContainer(container) {
			d.compare(Key{Kind: KindCustomization, Field: container})
			continue
		}
		for _, path := range customizationPaths {
			if containerOf(path) == container {
				d.compare(Key{Kind: KindCustomization, Field: path})
			}
		}
	}
	for _, path := range customizationPaths {
		if containerOf(path) == "" {
			d.compare(Key{Kind: KindCustomization, Field: path})
		}
	}
}

func containerOf(path string) string {
	for _, container := range customizationContainers {
		if strings.HasPrefix(path, container+".") {
			return container
		}
	}
	return ""
}

func unionKeys(a, b map[string]any) []string {
	keys := slices.Concat(slices.Collect(maps.Keys(a)), slices.Collect(maps.Keys(b)))
	slices.Sort(keys)
	return slices.Compact(keys)
}
