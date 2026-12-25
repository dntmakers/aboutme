package proposal

import (
	"bytes"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/project"
)

var ErrDocumentVersion = errors.New("proposal: a tool result has another document version")

type MergeInput struct {
	Stored    Snapshot
	Result    Snapshot
	Changes   []Change
	Named     []Key
	Refreshed []string
	Project   func(uuid.UUID) (project.Project, error)
	Now       time.Time
}

type MergedChange struct {
	Change
	Touched bool
}

type Merged struct {
	Changes []MergedChange
	Removed []uuid.UUID
	Written []Key
}

func (m Merged) Changed() bool {
	return len(m.Removed) > 0 || slices.ContainsFunc(m.Changes, func(c MergedChange) bool { return c.Touched })
}

type work struct {
	Change
	parts   map[string]parsedPart
	pins    map[uuid.UUID]Pin
	touched bool
}

type draft struct {
	version int32
	stored  *Values
	works   []*work
	removed []uuid.UUID
	written []Key
}

func Merge(input MergeInput) (Merged, error) {
	if input.Result.version() != input.Stored.version() {
		return Merged{}, ErrDocumentVersion
	}
	stored, err := ReadValues(input.Stored)
	if err != nil {
		return Merged{}, err
	}
	view, err := viewOf(stored, input.Stored, input.Changes)
	if err != nil {
		return Merged{}, err
	}
	before, err := diffParts(stored, view.Snapshot)
	if err != nil {
		return Merged{}, err
	}
	after, err := diffParts(stored, input.Result)
	if err != nil {
		return Merged{}, err
	}
	d, err := newDraft(stored, input)
	if err != nil {
		return Merged{}, err
	}
	if err = d.write(before, after, view.Applied, input.Now); err != nil {
		return Merged{}, err
	}
	d.refreshOrders(before, after, view.Applied)
	d.joinRelated()
	if err = d.pinProjects(input.Result.Doc, input.Refreshed, input.Project); err != nil {
		return Merged{}, err
	}
	return d.finish(input.Named), nil
}

func diffParts(stored *Values, next Snapshot) (map[string]Part, error) {
	values, err := ReadValues(next)
	if err != nil {
		return nil, err
	}
	parts, err := diffValues(stored, values)
	if err != nil {
		return nil, err
	}
	out := make(map[string]Part, len(parts))
	for _, part := range parts {
		out[part.Key] = part
	}
	return out, nil
}

func newDraft(stored *Values, input MergeInput) (*draft, error) {
	d := &draft{version: input.Stored.version(), stored: stored}
	for _, change := range input.Changes {
		item := &work{Change: change, parts: map[string]parsedPart{}, pins: map[uuid.UUID]Pin{}}
		for _, part := range change.Parts {
			key, err := ParseKey(part.Key)
			if err != nil && change.SchemaVersion == d.version {
				return nil, err
			}
			item.parts[part.Key] = parsedPart{Part: part, key: key}
		}
		for _, pin := range change.Projects {
			item.pins[pin.ID] = pin
		}
		d.works = append(d.works, item)
	}
	return d, nil
}

func (d *draft) write(before, after map[string]Part, applied map[string]bool, now time.Time) error {
	fresh := &work{
		Change: Change{SchemaVersion: d.version, CreatedAt: now},
		parts:  map[string]parsedPart{}, pins: map[uuid.UUID]Pin{},
	}
	joined := []*work{fresh}
	keys := slices.Concat(slices.Collect(maps.Keys(before)), slices.Collect(maps.Keys(after)))
	slices.Sort(keys)
	for _, name := range slices.Compact(keys) {
		old, had := before[name]
		part, has := after[name]
		if had && has && bytes.Equal(old.Result, part.Result) {
			continue
		}
		key, err := ParseKey(name)
		if err != nil {
			return err
		}
		d.written = append(d.written, key)
		if holder := d.holder(name); holder != nil {
			delete(holder.parts, name)
			holder.touched = true
			if has && applied[name] && !slices.Contains(joined, holder) {
				joined = append(joined, holder)
			}
		}
		if has {
			fresh.parts[name] = parsedPart{Part: part, key: key}
			fresh.touched = true
		}
	}
	if len(fresh.parts) > 0 {
		d.works = append(d.works, fresh)
		d.join(joined)
	}
	return nil
}

func (d *draft) holder(key string) *work {
	for _, item := range d.works {
		if _, ok := item.parts[key]; ok {
			return item
		}
	}
	return nil
}

func (d *draft) refreshOrders(before, after map[string]Part, applied map[string]bool) {
	for _, item := range d.current() {
		for name, part := range item.parts {
			old, had := before[name]
			next, has := after[name]
			if !part.key.isOrder() || applied[name] || !had || !has || !bytes.Equal(old.Result, next.Result) ||
				bytes.Equal(part.Base, next.Base) && bytes.Equal(part.Result, next.Result) {
				continue
			}
			item.parts[name] = parsedPart{Part: next, key: part.key}
			item.touched = true
		}
	}
}

func (d *draft) current() []*work {
	var out []*work
	for _, item := range d.works {
		if item.SchemaVersion == d.version {
			out = append(out, item)
		}
	}
	return out
}

func (d *draft) join(group []*work) {
	if len(group) < 2 {
		return
	}
	oldest := slices.MinFunc(group, func(a, b *work) int { return compareChanges(a.Change, b.Change) })
	oldest.touched = true
	for _, item := range group {
		if item == oldest {
			continue
		}
		maps.Copy(oldest.parts, item.parts)
		for id, pin := range item.pins {
			if held, ok := oldest.pins[id]; !ok || held.Revision < pin.Revision {
				oldest.pins[id] = pin
			}
		}
		d.drop(item)
	}
}

func (d *draft) drop(item *work) {
	d.works = slices.DeleteFunc(d.works, func(other *work) bool { return other == item })
	if item.ID != uuid.Nil {
		d.removed = append(d.removed, item.ID)
	}
}

func (d *draft) joinRelated() {
	items := d.current()
	relations := make([][]relation, len(items))
	for i, item := range items {
		for _, part := range item.parts {
			if d.stored.State(part.key, part.Part) == StateOpen {
				relations[i] = append(relations[i], relationOf(part.key, part.Part))
			}
		}
	}
	group := make([]int, len(items))
	for i := range items {
		group[i] = i
		for j := range i {
			if group[j] != group[i] && anyRelated(relations[i], relations[j]) {
				from, to := group[i], group[j]
				for k := range i + 1 {
					if group[k] == from {
						group[k] = to
					}
				}
			}
		}
	}
	for root := range items {
		var members []*work
		for i, item := range items {
			if group[i] == root {
				members = append(members, item)
			}
		}
		d.join(members)
	}
}

func anyRelated(a, b []relation) bool {
	for _, left := range a {
		for _, right := range b {
			if related(left, right) {
				return true
			}
		}
	}
	return false
}

func (d *draft) finish(named []Key) Merged {
	for _, item := range slices.Clone(d.works) {
		if len(item.parts) == 0 {
			d.drop(item)
		}
	}
	slices.SortFunc(d.works, func(a, b *work) int { return compareChanges(a.Change, b.Change) })
	out := Merged{Removed: d.removed, Written: d.written}
	for _, item := range d.works {
		change := item.Change
		if item.touched {
			change.Parts = make([]Part, 0, len(item.parts))
			for _, part := range item.parts {
				change.Parts = append(change.Parts, part.Part)
			}
			sortParts(change.Parts)
			change.Projects = slices.SortedFunc(maps.Values(item.pins), func(a, b Pin) int {
				return slices.Compare(a.ID[:], b.ID[:])
			})
		}
		out.Changes = append(out.Changes, MergedChange{Change: change, Touched: item.touched})
	}
	for _, key := range named {
		if !slices.Contains(out.Written, key) && d.holder(key.String()) != nil {
			out.Written = append(out.Written, key)
		}
	}
	return out
}
