package protocol

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"reflect"
)

const (
	commandLimit = 16 << 10
	receiptLimit = 4 << 10
	statusLimit  = 4 << 10
	defaultLimit = 64 << 10
)

var (
	ErrSize      = errors.New("protocol: too large")
	ErrSyntax    = errors.New("protocol: malformed JSON")
	ErrCanonical = errors.New("protocol: not canonical")
	ErrInvalid   = errors.New("protocol: invalid value")
)

type validator interface{ Validate() error }

type limited interface{ byteLimit() int }

func Decode[T any](raw []byte) (T, error) {
	var zero, value T
	if len(raw) > byteLimit(zero) {
		return zero, ErrSize
	}
	if err := json.Unmarshal(raw, &value, json.RejectUnknownMembers(true)); err != nil {
		return zero, ErrSyntax
	}
	encoded, err := Encode(value)
	if err != nil {
		return zero, err
	}
	if !bytes.Equal(raw, encoded) {
		return zero, ErrCanonical
	}
	return value, nil
}

func DecodeEmbedded[T any](raw []byte) (T, error) {
	var zero T
	if len(raw) > byteLimit(zero) {
		return zero, ErrSize
	}
	canonical := jsontext.Value(bytes.Clone(raw))
	if err := canonical.Canonicalize(); err != nil {
		return zero, ErrSyntax
	}
	return Decode[T](canonical)
}

func Encode(v any) ([]byte, error) {
	checked, ok := v.(validator)
	if !ok || isNilPointer(v) {
		return nil, invalid("type")
	}
	if err := checked.Validate(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, ErrSyntax
	}
	canonical := jsontext.Value(raw)
	if err := canonical.Canonicalize(); err != nil {
		return nil, ErrSyntax
	}
	if len(canonical) > byteLimit(v) {
		return nil, ErrSize
	}
	return canonical, nil
}

func HashOf(v any) (Hash, error) {
	raw, err := Encode(v)
	if err != nil {
		return "", err
	}
	return HashBytes(raw), nil
}

func HashBytes(raw []byte) Hash {
	sum := sha256.Sum256(raw)
	return Hash("sha256:" + hex.EncodeToString(sum[:]))
}

func Token(b Binding) (string, error) {
	raw, err := Encode(b)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func byteLimit(v any) int {
	if l, ok := v.(limited); ok {
		return l.byteLimit()
	}
	return defaultLimit
}

func isNilPointer(v any) bool {
	value := reflect.ValueOf(v)
	return value.Kind() == reflect.Pointer && value.IsNil()
}

type member struct {
	name  string
	value any
}

func marshalMembers(enc *jsontext.Encoder, members []member) error {
	if err := enc.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}
	for _, m := range members {
		if err := enc.WriteToken(jsontext.String(m.name)); err != nil {
			return err
		}
		if err := json.MarshalEncode(enc, m.value); err != nil {
			return err
		}
	}
	return enc.WriteToken(jsontext.EndObject)
}

func unmarshalMembers(raw jsontext.Value, members []member) error {
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	if len(fields) != len(members) {
		return ErrSyntax
	}
	for _, m := range members {
		field, ok := fields[m.name]
		if !ok {
			return ErrSyntax
		}
		if err := json.Unmarshal(field, m.value, json.RejectUnknownMembers(true)); err != nil {
			return err
		}
	}
	return nil
}

func clearMembers(members []member) {
	for _, m := range members {
		reflect.ValueOf(m.value).Elem().SetZero()
	}
}
