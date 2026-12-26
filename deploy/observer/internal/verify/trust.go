package verify

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/tuf"
	"github.com/theupdateframework/go-tuf/v2/metadata/fetcher"
)

type TrustRoot struct {
	cacheDir string

	mu       sync.Mutex
	material root.TrustedMaterial
}

func NewTrustRoot(cacheDir string, fixed root.TrustedMaterial) *TrustRoot {
	return &TrustRoot{cacheDir: cacheDir, material: fixed}
}

// sigstore-go's NewLiveTrustedRoot refreshes TUF daily for the life of the process, so it takes no run context (sigstore-go root).
func (t *TrustRoot) Material() (root.TrustedMaterial, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.material != nil {
		return t.material, nil
	}
	// The default TUF fetcher's HTTP client has no timeout, so a hanging mirror could outlast the run (go-tuf fetcher).
	f := fetcher.NewDefaultFetcher()
	f.SetHTTPClient(&http.Client{Timeout: 10 * time.Second})
	opts := tuf.DefaultOptions().WithFetcher(f)
	if t.cacheDir == "" {
		opts = opts.WithDisableLocalCache()
	} else {
		opts = opts.WithCachePath(t.cacheDir)
	}
	material, err := root.NewLiveTrustedRoot(opts)
	if err != nil {
		return nil, fmt.Errorf("trust root: %w", err)
	}
	t.material = material
	return material, nil
}
