package mcpapi

import (
	"encoding/base64"
	"testing"
	"time"

	"danny.vn/aboutme/apps/server/internal/store"
)

type noOAuthQueries struct{ store.OAuthQueries }

func TestBearer_RefusesNativeTokensBeforeAnyLookup(t *testing.T) {
	t.Parallel()
	bearer, err := NewBearer(BearerDependencies{Queries: noOAuthQueries{}, Clock: time.Now, PublicOrigin: bearerPublicOrigin})
	if err != nil {
		t.Fatal(err)
	}
	body := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	for _, prefix := range []string{"amna_", "amnr_", "amnc_"} {
		_, err := bearer.Authenticate(bearerRequest("Bearer " + prefix + body))
		assertClosedUnauthorized(t, err)
	}
}
