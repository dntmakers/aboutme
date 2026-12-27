package proposal

import (
	"time"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/project"
)

type Pin struct {
	ID        uuid.UUID        `json:"id"`
	Revision  int64            `json:"revision,string"`
	Slug      string           `json:"slug"`
	UpdatedAt time.Time        `json:"updatedAt"`
	Document  project.Document `json:"document"`
}

type PinState string

const (
	PinCurrent PinState = "current"
	PinChanged PinState = "changed"
	PinMissing PinState = "missing"
)

func PinOf(source project.Project) Pin {
	return Pin{ID: source.ID, Revision: source.Revision, Slug: source.Slug, UpdatedAt: source.UpdatedAt, Document: source.Document}
}

func (p Pin) state(library map[uuid.UUID]int64) PinState {
	revision, ok := library[p.ID]
	switch {
	case !ok:
		return PinMissing
	case revision != p.Revision:
		return PinChanged
	default:
		return PinCurrent
	}
}

type entryPlace struct {
	section string
	project uuid.UUID
}

func linkedEntries(doc schema.Resume) map[string]entryPlace {
	places := map[string]entryPlace{}
	for key, section := range doc.Content {
		for _, entry := range section.ProjectEntries {
			if entry.ProjectID == nil {
				continue
			}
			if id, ok := parseProject(*entry.ProjectID); ok {
				places[entry.ID] = entryPlace{section: key, project: id}
			}
		}
	}
	return places
}

func (k Key) belongsTo(entry string, place entryPlace) bool {
	switch k.Kind {
	case KindEntry, KindEntryField:
		return k.Entry == entry && k.Section == place.section
	case KindSection:
		return k.Section == place.section
	default:
		return false
	}
}

func (d *draft) pinProjects(next schema.Resume, refreshed []string, read func(uuid.UUID) (project.Project, error)) error {
	places := linkedEntries(next)
	for entry, place := range places {
		if !d.touches(entry, place, refreshed) {
			continue
		}
		holders := d.holders(entry, place)
		if len(holders) == 0 {
			continue
		}
		current, err := read(place.project)
		if err != nil {
			return err
		}
		pin := PinOf(current)
		for _, holder := range holders {
			if old, ok := holder.pins[pin.ID]; !ok || old.Revision != pin.Revision {
				holder.pins[pin.ID] = pin
				holder.touched = true
			}
		}
	}
	for _, work := range d.current() {
		for id := range work.pins {
			if !work.holdsPin(d.stored, id, places) {
				delete(work.pins, id)
				work.touched = true
			}
		}
	}
	return nil
}

func (d *draft) touches(entry string, place entryPlace, refreshed []string) bool {
	for _, id := range refreshed {
		if id == entry {
			return true
		}
	}
	for _, key := range d.written {
		if key.belongsTo(entry, place) {
			return true
		}
	}
	return false
}

func (d *draft) holders(entry string, place entryPlace) []*work {
	var out []*work
	for _, candidate := range d.current() {
		for _, part := range candidate.parts {
			if part.key.belongsTo(entry, place) && d.stored.State(part.key, part.Part) == StateOpen {
				out = append(out, candidate)
				break
			}
		}
	}
	return out
}

func (w *work) holdsPin(stored *Values, project uuid.UUID, places map[string]entryPlace) bool {
	for _, part := range w.parts {
		if referencesOf(part.key, part.Result).projects[project] || stored.State(part.key, part.Part) == StateMoved {
			return true
		}
		for entry, place := range places {
			if place.project == project && part.key.belongsTo(entry, place) {
				return true
			}
		}
	}
	return false
}
