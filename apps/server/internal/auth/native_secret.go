package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/oauth2"
)

const (
	nativeAccessPrefix  = "amna_"
	nativeRefreshPrefix = "amnr_"
	nativeCodePrefix    = "amnc_"
)

const (
	nativeSecretBytes = 32
	nativeSecretChars = 43
)

// RFC 7636 section 4.1 bounds the code verifier to 43-128 characters.
const (
	nativeVerifierMinChars = 43
	nativeVerifierMaxChars = 128
)

func newNativeSecret(prefix string) (raw string, digest []byte, err error) {
	var secret [nativeSecretBytes]byte
	if _, err = rand.Read(secret[:]); err != nil {
		return "", nil, fmt.Errorf("generate native secret: %w", err)
	}
	raw = prefix + base64.RawURLEncoding.EncodeToString(secret[:])
	return raw, nativeSecretDigest(raw), nil
}

func parseNativeSecret(prefix, raw string) ([]byte, bool) {
	body, found := strings.CutPrefix(raw, prefix)
	if !found || !isNativeSecretText(body) {
		return nil, false
	}
	return nativeSecretDigest(raw), true
}

func nativeSecretDigest(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func isNativeSecretText(raw string) bool {
	if len(raw) != nativeSecretChars {
		return false
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(raw)
	return err == nil && len(decoded) == nativeSecretBytes
}

func nativeVerifierMatches(challenge, verifier string) bool {
	if !isNativeVerifier(verifier) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(oauth2.S256ChallengeFromVerifier(verifier)), []byte(challenge)) == 1
}

func isNativeVerifier(raw string) bool {
	if len(raw) < nativeVerifierMinChars || len(raw) > nativeVerifierMaxChars {
		return false
	}
	for i := range len(raw) {
		switch c := raw[i]; {
		case c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c >= '0' && c <= '9':
		case c == '-', c == '.', c == '_', c == '~':
		default:
			return false
		}
	}
	return true
}
