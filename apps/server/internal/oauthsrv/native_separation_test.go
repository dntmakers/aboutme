package oauthsrv

import (
	"encoding/base64"
	"testing"
)

func TestParseToken_RefusesNativeAppTokens(t *testing.T) {
	t.Parallel()
	body := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	for _, prefix := range []string{"amna_", "amnr_", "amnc_"} {
		if _, _, err := ParseToken(prefix + body); err == nil {
			t.Errorf("ParseToken(%s...) accepted a native app token", prefix)
		}
	}
	if _, _, err := ParseToken("amat_" + body); err != nil {
		t.Errorf("ParseToken(amat_...) error = %v", err)
	}
}
