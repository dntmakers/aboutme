package protocol

import (
	"cmp"
	"fmt"
	"unicode/utf8"
)

const (
	SchemaVersion = 1
	MaxInteger    = 1<<53 - 1

	maxText = 256
)

func invalid(what string) error { return fmt.Errorf("%w: %s", ErrInvalid, what) }

func require(ok bool, what string) error {
	if !ok {
		return invalid(what)
	}
	return nil
}

func schemaOne(v uint64) error { return require(v == SchemaVersion, "schema") }

func attemptOne(v uint64) error { return require(v == 1, "attempt") }

func integers(values ...uint64) error {
	for _, v := range values {
		if v > MaxInteger {
			return invalid("integer")
		}
	}
	return nil
}

func texts(values ...string) error {
	for _, v := range values {
		if len(v) > maxText || !utf8.ValidString(v) {
			return invalid("string")
		}
	}
	return nil
}

func optionalText(v *string) error {
	if v == nil {
		return nil
	}
	return texts(*v)
}

func optional[T validator](v *T) error {
	if v == nil {
		return nil
	}
	return (*v).Validate()
}

func required[T validator](v *T) error {
	if v == nil {
		return invalid("null")
	}
	return (*v).Validate()
}

func each[T validator](values []T) error {
	for _, v := range values {
		if err := v.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func unique[T any, K comparable](values []T, key func(T) K) error {
	seen := make(map[K]bool, len(values))
	for _, v := range values {
		if seen[key(v)] {
			return invalid("duplicate entry")
		}
		seen[key(v)] = true
	}
	return nil
}

func ascending[T any, K cmp.Ordered](values []T, key func(T) K) error {
	for i := 1; i < len(values); i++ {
		if key(values[i-1]) >= key(values[i]) {
			return invalid("entry order")
		}
	}
	return nil
}

func same[T any](v T) T { return v }

func equal[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
