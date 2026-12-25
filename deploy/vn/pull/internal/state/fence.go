package state

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	fenceLimit = 128 << 10

	deliveryField   = "delivery"
	minimumTagField = "minimum_tag"
	minimumField    = "minimum_release"
)

type Fence struct {
	MinimumTag  protocol.Tag
	Operation   *Operation
	Delivery    *protocol.DeliveryState
	DeliveryErr error
	members     []member
}

type Operation struct{ ID, Kind, Tag, StartedAt, CheckedAt string }

type member struct {
	name  string
	value jsontext.Value
}

type operationField struct {
	name  string
	value *string
}

func (o *Operation) fields() []operationField {
	return []operationField{
		{"operation_id", &o.ID},
		{"operation_kind", &o.Kind},
		{"operation_tag", &o.Tag},
		{"operation_started_at", &o.StartedAt},
		{"operation_checked_at", &o.CheckedAt},
	}
}

func (s *Store) Fence(context.Context) (Fence, error) {
	if err := s.mountedData(); err != nil {
		return Fence{}, err
	}
	return s.readFence()
}

func (s *Store) readFence() (Fence, error) {
	raw, err := s.files.Read(s.paths.Fence, fenceLimit)
	if err != nil {
		return Fence{}, fmt.Errorf("state: read fence: %w", err)
	}
	return parseFence(raw)
}

func (s *Store) UpdateFence(ctx context.Context, update func(*Fence) error) (err error) {
	if err = s.mountedData(); err != nil {
		return err
	}
	lock, err := s.lockFence(ctx)
	if err != nil {
		return err
	}
	defer closeInto(&err, lock)
	current, err := s.readFence()
	if err != nil {
		return err
	}
	next := current.clone()
	before, err := current.encodedDelivery()
	if err != nil {
		return err
	}
	if err = update(&next); err != nil {
		return err
	}
	if next.MinimumTag != current.MinimumTag {
		return fmt.Errorf("%w: only fence.sh raise changes the minimum tag", ErrUnsafe)
	}
	after, err := next.encodedDelivery()
	if err != nil {
		return err
	}
	if err = checkFloor(current, next); err != nil {
		return err
	}
	if next.sameAs(current, before, after) {
		if err = s.files.SyncDir(filepath.Dir(s.paths.Fence)); err != nil {
			return err
		}
		return s.statusAfter(ctx, current)
	}
	raw, err := renderFence(current.members, next, after)
	if err != nil {
		return err
	}
	if len(raw) > fenceLimit {
		return fmt.Errorf("state: write fence: %w", protocol.ErrSize)
	}
	written, err := parseFence(raw)
	if err != nil {
		return err
	}
	if err := s.replace(s.paths.Fence, raw, 0o644); err != nil {
		return fmt.Errorf("state: write fence: %w", err)
	}
	return s.statusAfter(ctx, written)
}

func (s *Store) lockFence(ctx context.Context) (io.Closer, error) {
	lock, err := s.files.Lock(ctx, filepath.Join(filepath.Dir(s.paths.Fence), "fence.lock"), lockWait)
	if err != nil {
		return nil, err
	}
	if err := s.mountedData(); err != nil {
		return nil, errors.Join(err, lock.Close())
	}
	return lock, nil
}

func (f Fence) clone() Fence {
	c := f
	c.members = slices.Clone(f.members)
	if f.Operation != nil {
		operation := *f.Operation
		c.Operation = &operation
	}
	if f.Delivery != nil {
		if raw := f.value(deliveryField); raw != nil {
			if state, err := protocol.DecodeEmbedded[protocol.DeliveryState](raw); err == nil {
				c.Delivery = &state
			}
		}
	}
	return c
}

func (f Fence) value(name string) jsontext.Value {
	for _, m := range f.members {
		if m.name == name {
			return m.value
		}
	}
	return nil
}

func (f Fence) encodedDelivery() ([]byte, error) {
	if f.Delivery == nil {
		return nil, nil
	}
	raw, err := protocol.Encode(*f.Delivery)
	if err != nil {
		return nil, fmt.Errorf("state: encode delivery: %w", err)
	}
	return raw, nil
}

func (f Fence) sameAs(current Fence, before, after []byte) bool {
	if (f.DeliveryErr == nil) != (current.DeliveryErr == nil) || !bytes.Equal(before, after) {
		return false
	}
	var a, b Operation
	if f.Operation != nil {
		a = *f.Operation
	}
	if current.Operation != nil {
		b = *current.Operation
	}
	return a == b
}

func checkFloor(current, next Fence) error {
	if next.Delivery == nil {
		return nil
	}
	tag := next.Delivery.Expectation.Installed.MinimumTag
	if tag == current.MinimumTag {
		return nil
	}
	if current.Delivery != nil && tag == current.Delivery.Expectation.Installed.MinimumTag {
		return nil
	}
	return fmt.Errorf("%w: installed minimum tag differs from the fence floor", ErrUnsafe)
}

func parseFence(raw []byte) (Fence, error) {
	members, err := parseMembers(raw)
	if err != nil {
		return Fence{}, fmt.Errorf("%w: malformed fence", ErrUnsafe)
	}
	f := Fence{members: members}
	tag, ok := stringValue(f.value(minimumTagField))
	f.MinimumTag = protocol.Tag(tag)
	if !ok || f.MinimumTag.Validate() != nil || !releaseNumber(f.value(minimumField), f.MinimumTag) {
		return Fence{}, fmt.Errorf("%w: fence floor", ErrUnsafe)
	}
	var operation Operation
	for _, field := range operation.fields() {
		value := f.value(field.name)
		if value == nil || value.Kind() == 'n' {
			continue
		}
		text, ok := stringValue(value)
		if !ok {
			return Fence{}, fmt.Errorf("%w: fence %s", ErrUnsafe, field.name)
		}
		*field.value = text
		f.Operation = &operation
	}
	if value := f.value(deliveryField); value != nil {
		state, err := protocol.DecodeEmbedded[protocol.DeliveryState](value)
		if err != nil {
			f.DeliveryErr = fmt.Errorf("state: decode delivery: %w", err)
		} else {
			f.Delivery = &state
		}
	}
	return f, nil
}

func parseMembers(raw []byte) ([]member, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	open, err := dec.ReadToken()
	if err != nil || open.Kind() != '{' {
		return nil, ErrUnsafe
	}
	var members []member
	for dec.PeekKind() != '}' {
		name, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		key := name.String()
		value, err := dec.ReadValue()
		if err != nil {
			return nil, err
		}
		members = append(members, member{key, value.Clone()})
	}
	if _, err := dec.ReadToken(); err != nil {
		return nil, err
	}
	if _, err := dec.ReadToken(); !errors.Is(err, io.EOF) {
		return nil, ErrUnsafe
	}
	return members, nil
}

func stringValue(value jsontext.Value) (string, bool) {
	var text string
	if value.Kind() != '"' || json.Unmarshal(value, &text) != nil {
		return "", false
	}
	return text, true
}

func releaseNumber(value jsontext.Value, tag protocol.Tag) bool {
	if value.Kind() != '0' {
		return false
	}
	number, err := strconv.ParseFloat(string(value), 64)
	if err != nil {
		return false
	}
	want := 0
	for _, part := range strings.Split(strings.TrimPrefix(string(tag), "v"), ".") {
		n, err := strconv.Atoi(part)
		if err != nil {
			return false
		}
		want = want*1000 + n
	}
	return number == float64(want)
}

func renderFence(loaded []member, next Fence, encodedDelivery []byte) ([]byte, error) {
	members := slices.Clone(loaded)
	set := func(name string, value jsontext.Value) {
		i := slices.IndexFunc(members, func(m member) bool { return m.name == name })
		switch {
		case value == nil && i >= 0:
			members = slices.Delete(members, i, i+1)
		case value != nil && i >= 0:
			members[i].value = value
		case value != nil:
			members = append(members, member{name, value})
		}
	}
	var operation Operation
	if next.Operation != nil {
		operation = *next.Operation
	}
	for _, field := range operation.fields() {
		var value jsontext.Value
		if *field.value != "" {
			quoted, err := jsontext.AppendQuote(nil, *field.value)
			if err != nil {
				return nil, fmt.Errorf("%w: fence %s is not UTF-8", ErrUnsafe, field.name)
			}
			value = quoted
		}
		set(field.name, value)
	}
	switch {
	case next.Delivery != nil:
		set(deliveryField, encodedDelivery)
	case next.DeliveryErr == nil:
		set(deliveryField, nil)
	}
	out := []byte("{")
	for i, m := range members {
		if i > 0 {
			out = append(out, ',')
		}
		out = append(out, "\n  "...)
		var err error
		if out, err = jsontext.AppendQuote(out, m.name); err != nil {
			return nil, err
		}
		out = append(out, ": "...)
		out = append(out, m.value...)
	}
	return append(out, "\n}\n"...), nil
}
