package auth

import (
	"bytes"
	"crypto/sha256"
	"strings"
	"testing"
)

func TestNativeSecret_HasThirtyTwoRandomBytesAndADigest(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, prefix := range []string{nativeAccessPrefix, nativeRefreshPrefix, nativeCodePrefix} {
		raw, digest, err := newNativeSecret(prefix)
		if err != nil {
			t.Fatal(err)
		}
		body, found := strings.CutPrefix(raw, prefix)
		if !found || !isNativeSecretText(body) || seen[body] {
			t.Fatalf("%s secret has the wrong shape or repeats", prefix)
		}
		seen[body] = true
		want := sha256.Sum256([]byte(raw))
		if !bytes.Equal(digest, want[:]) {
			t.Fatalf("%s digest is not the SHA-256 of the whole token", prefix)
		}
		parsed, ok := parseNativeSecret(prefix, raw)
		if !ok || !bytes.Equal(parsed, digest) {
			t.Fatalf("%s secret does not parse back to its digest", prefix)
		}
	}
}

func TestParseNativeSecret_RefusesEveryOtherShape(t *testing.T) {
	t.Parallel()
	body := strings.Repeat("A", 43)
	for name, raw := range map[string]string{
		"empty":                "",
		"prefix only":          nativeAccessPrefix,
		"no prefix":            body,
		"refresh prefix":       nativeRefreshPrefix + body,
		"code prefix":          nativeCodePrefix + body,
		"assistant prefix":     "amat_" + body,
		"upper case prefix":    "AMNA_" + body,
		"short":                nativeAccessPrefix + body[:42],
		"long":                 nativeAccessPrefix + body + "A",
		"padding":              nativeAccessPrefix + body[:42] + "=",
		"standard alphabet":    nativeAccessPrefix + body[:42] + "+",
		"non-canonical ending": nativeAccessPrefix + body[:42] + "B",
		"leading space":        " " + nativeAccessPrefix + body,
		"trailing newline":     nativeAccessPrefix + body + "\n",
	} {
		if _, ok := parseNativeSecret(nativeAccessPrefix, raw); ok {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, ok := parseNativeSecret(nativeAccessPrefix, nativeAccessPrefix+body); !ok {
		t.Error("the canonical shape was refused")
	}
}

func TestNativeVerifierMatches(t *testing.T) {
	t.Parallel()
	const verifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	const challenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	if !nativeVerifierMatches(challenge, verifier) {
		t.Fatal("the RFC 7636 appendix B pair does not match")
	}
	for name, wrong := range map[string]string{
		"empty":             "",
		"the challenge":     challenge,
		"one character off": verifier[:42] + "l",
		"too short":         verifier[:42],
		"too long":          strings.Repeat("a", 129),
		"invalid character": verifier[:42] + "!",
	} {
		if nativeVerifierMatches(challenge, wrong) {
			t.Errorf("%s: matched", name)
		}
	}
}
