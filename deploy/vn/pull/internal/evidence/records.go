package evidence

import (
	"cmp"
	"errors"
	"io/fs"
	"path/filepath"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

const (
	recordLimit     = 64 << 10
	observationName = "observation.json"
	budgetName      = "budget.json"
	proofName       = "proof.json"
	budgetLock      = ".budget.lock"
	sourceLock      = ".source.lock"
	privateFile     = 0o600
	privateDir      = 0o700
)

type records struct {
	files state.Files
	dir   string
}

func (r records) open() error {
	if err := r.files.Mkdir(r.dir, privateDir); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}

func load[T any](r records, name string) (T, error) {
	raw, err := r.files.Read(filepath.Join(r.dir, name), recordLimit)
	if err != nil {
		var zero T
		return zero, err
	}
	return protocol.Decode[T](raw)
}

func (r records) save(name string, value any) error {
	raw, err := protocol.Encode(value)
	if err != nil {
		return err
	}
	path := filepath.Join(r.dir, name)
	temp := filepath.Join(r.dir, "."+name+".tmp")
	if err = r.files.Remove(temp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	file, err := r.files.Create(temp, privateFile)
	if err != nil {
		return err
	}
	_, err = file.Write(raw)
	if err == nil {
		err = file.Sync()
	}
	if err = cmp.Or(err, file.Close()); err != nil {
		return err
	}
	if err := r.files.Rename(temp, path); err != nil {
		return err
	}
	return r.files.SyncDir(r.dir)
}

type Read struct {
	Resource string        `json:"resource"`
	Date     protocol.Time `json:"date"`
	Received protocol.Time `json:"received"`
}

type Proof struct {
	Schema      uint64         `json:"schema"`
	Tag         protocol.Tag   `json:"tag"`
	RequestHash *protocol.Hash `json:"request_hash"`
	Reads       []Read         `json:"reads"`
}

func (p Proof) Validate() error {
	if p.Schema != protocol.SchemaVersion || len(p.Reads) == 0 {
		return protocol.ErrInvalid
	}
	if p.RequestHash != nil {
		if err := p.RequestHash.Validate(); err != nil {
			return err
		}
	}
	for _, read := range p.Reads {
		if err := cmp.Or(read.Date.Validate(), read.Received.Validate()); err != nil || read.Resource == "" {
			return protocol.ErrInvalid
		}
	}
	return p.Tag.Validate()
}
