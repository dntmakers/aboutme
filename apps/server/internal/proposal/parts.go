package proposal

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"

	schema "danny.vn/aboutme/packages/schema/gen/go"
)

type Kind string

const (
	KindTitle         Kind = "title"
	KindLanguage      Kind = "language"
	KindFullName      Kind = "fullName"
	KindHeadline      Kind = "headline"
	KindDetails       Kind = "details"
	KindPhoto         Kind = "photo"
	KindPhotoCrop     Kind = "photoCrop"
	KindStructure     Kind = "structure"
	KindSection       Kind = "section"
	KindSectionName   Kind = "sectionName"
	KindSectionIcon   Kind = "sectionIcon"
	KindEntryOrder    Kind = "entryOrder"
	KindEntry         Kind = "entry"
	KindEntryField    Kind = "entryField"
	KindCustomization Kind = "customization"
)

const (
	headerPath     = "header"
	pageMarginPath = "spacing.pageMargin"
)

var ErrInvalidKey = errors.New("proposal: invalid part key")

type Key struct {
	Kind    Kind
	Section string
	Entry   string
	Field   string
}

type Part struct {
	Key    string          `json:"key"`
	Base   json.RawMessage `json:"base,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
}

var (
	sectionKeyPattern = regexp.MustCompile(`^([a-z]{1,36}|[0-9a-f-]{36})$`)
	entryIDPattern    = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
)

var fixedKeys = map[string]Kind{
	"metadata:title":    KindTitle,
	"metadata:lng":      KindLanguage,
	"personal:fullName": KindFullName,
	"personal:headline": KindHeadline,
	"personal:details":  KindDetails,
	"photo:object":      KindPhoto,
	"photo:crop":        KindPhotoCrop,
	"structure":         KindStructure,
}

var fixedKeyNames = map[Kind]string{
	KindTitle:     "metadata:title",
	KindLanguage:  "metadata:lng",
	KindFullName:  "personal:fullName",
	KindHeadline:  "personal:headline",
	KindDetails:   "personal:details",
	KindPhoto:     "photo:object",
	KindPhotoCrop: "photo:crop",
	KindStructure: "structure",
}

var entryFields = map[schema.SectionType][]string{
	schema.Profile:           {"isHidden", "text"},
	schema.Work:              {"city", "country", "dates", "description", "employer", "employerLink", "isHidden", "jobTitle"},
	schema.Education:         {"city", "country", "dates", "degree", "description", "isHidden", "school", "schoolLink"},
	schema.Skill:             {"infoHtml", "isHidden", "level", "name"},
	schema.Language:          {"isHidden", "level", "name"},
	schema.Certificate:       {"date", "description", "isHidden", "issuer", "title", "titleLink"},
	schema.Project:           {"dates", "description", "isHidden", "link", "projectId", "subtitle", "title"},
	schema.SectionTypeCustom: {"city", "dates", "description", "isHidden", "subtitle", "title", "titleLink"},
}

var customizationContainers = []string{headerPath, pageMarginPath}

var customizationPaths = []string{
	"colorScheme",
	"colors.accent", "colors.background", "colors.primary", "colors.surface", "colors.text",
	"dateFormat",
	"font.baseSizePx", "font.family", "font.textAlign",
	"header.align", "header.detailsLayout", "header.iconStyle", "header.photoPosition",
	"heading.showRule", "heading.style",
	"layout.columns", "layout.surfaceTarget",
	"pageFormat",
	"sectionDisplay.language.style", "sectionDisplay.skill.style",
	"spacing.entryGap", "spacing.lineHeight", "spacing.pageMargin.x", "spacing.pageMargin.y", "spacing.sectionGap",
}

func CustomizationPaths() []string { return slices.Clone(customizationPaths) }

func (k Key) String() string {
	switch k.Kind {
	case KindSection:
		return "section:" + k.Section
	case KindSectionName:
		return "section:" + k.Section + ":displayName"
	case KindSectionIcon:
		return "section:" + k.Section + ":iconKey"
	case KindEntryOrder:
		return "section:" + k.Section + ":entryOrder"
	case KindEntry:
		return "entry:" + k.Section + ":" + k.Entry
	case KindEntryField:
		return "entry:" + k.Section + ":" + k.Entry + ":" + k.Field
	case KindCustomization:
		return "customization:" + k.Field
	default:
		return fixedKeyNames[k.Kind]
	}
}

func (k Key) isOrder() bool { return k.Kind == KindEntryOrder || k.Kind == KindStructure }

func ParseKey(raw string) (Key, error) {
	if kind, ok := fixedKeys[raw]; ok {
		return Key{Kind: kind}, nil
	}
	fields := strings.Split(raw, ":")
	switch {
	case fields[0] == "customization" && len(fields) == 2:
		if slices.Contains(customizationPaths, fields[1]) || slices.Contains(customizationContainers, fields[1]) {
			return Key{Kind: KindCustomization, Field: fields[1]}, nil
		}
	case fields[0] == "section" && len(fields) <= 3 && len(fields) >= 2 && sectionKeyPattern.MatchString(fields[1]):
		if len(fields) == 2 {
			return Key{Kind: KindSection, Section: fields[1]}, nil
		}
		for _, kind := range []Kind{KindSectionName, KindSectionIcon, KindEntryOrder} {
			if key := (Key{Kind: kind, Section: fields[1]}); key.String() == raw {
				return key, nil
			}
		}
	case fields[0] == "entry" && len(fields) >= 3 && len(fields) <= 4 &&
		sectionKeyPattern.MatchString(fields[1]) && entryIDPattern.MatchString(fields[2]):
		if len(fields) == 3 {
			return Key{Kind: KindEntry, Section: fields[1], Entry: fields[2]}, nil
		}
		if isEntryField(fields[3]) {
			return Key{Kind: KindEntryField, Section: fields[1], Entry: fields[2], Field: fields[3]}, nil
		}
	}
	return Key{}, ErrInvalidKey
}

func DescribeKey(raw string) Key {
	if key, err := ParseKey(raw); err == nil {
		return key
	}
	fields := strings.SplitN(raw, ":", 4)
	if len(fields) == 4 && fields[0] == "entry" && sectionKeyPattern.MatchString(fields[1]) && entryIDPattern.MatchString(fields[2]) {
		return Key{Kind: KindEntryField, Section: fields[1], Entry: fields[2], Field: fields[3]}
	}
	return Key{Kind: KindCustomization, Field: strings.TrimPrefix(raw, "customization:")}
}

func isEntryField(name string) bool {
	for _, fields := range entryFields {
		if slices.Contains(fields, name) {
			return true
		}
	}
	return false
}
