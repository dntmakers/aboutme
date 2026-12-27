package track

import (
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

type Cursor struct {
	Date string
	ID   uuid.UUID
}

type Filter struct {
	Kind       string
	Technology string
	ProjectID  *uuid.UUID
	From       string
	To         string
	Text       string
	After      *Cursor
	Limit      int32
}

func (c Cursor) String() string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.Date + "/" + c.ID.String()))
}

func parseCursor(value string) (Cursor, bool) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil {
		return Cursor{}, false
	}
	date, rest, found := strings.Cut(string(raw), "/")
	if _, ok := parseDate(date); !found || !ok {
		return Cursor{}, false
	}
	id, err := uuid.Parse(rest)
	if err != nil || id.String() != rest {
		return Cursor{}, false
	}
	return Cursor{Date: date, ID: id}, true
}

func ParseFilter(rawQuery string) (Filter, error) {
	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return Filter{}, ErrFilter
	}
	return FilterOf(values)
}

func FilterOf(values url.Values) (Filter, error) {
	filter := Filter{Limit: DefaultPageSize}
	for name, given := range values {
		if len(given) != 1 || !filter.set(name, given[0]) {
			return Filter{}, ErrFilter
		}
	}
	if filter.From != "" && filter.To != "" && filter.From > filter.To {
		return Filter{}, ErrFilter
	}
	return filter, nil
}

func (f *Filter) set(name, value string) bool {
	switch name {
	case "kind":
		f.Kind = value
		return validKind(value)
	case "technology":
		f.Technology = value
		return singleLine(value) && runesBetween(value, 1, MaxTechnologyRunes)
	case "projectId":
		id, err := uuid.Parse(value)
		f.ProjectID = &id
		return err == nil && len(value) == len(id.String())
	case "from":
		f.From = value
		_, ok := parseDate(value)
		return ok
	case "to":
		f.To = value
		_, ok := parseDate(value)
		return ok
	case "q":
		f.Text = strings.TrimSpace(value)
		return plainText(f.Text, false) && runesBetween(f.Text, 1, MaxSearchRunes)
	case "cursor":
		cursor, ok := parseCursor(value)
		f.After = &cursor
		return ok
	case "limit":
		limit, err := strconv.ParseInt(value, 10, 32)
		f.Limit = int32(limit)
		return err == nil && strconv.FormatInt(limit, 10) == value && limit >= 1 && limit <= MaxPageSize
	default:
		return false
	}
}

func likePattern(text string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(text) + "%"
}
