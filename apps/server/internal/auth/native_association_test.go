package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/config"
	"danny.vn/aboutme/apps/server/internal/store"
)

func newNativeRoutes(t *testing.T, native config.NativeAppConfig) http.Handler {
	t.Helper()
	svc, err := auth.NewService(testLogger(), config.Config{PublicOrigin: testPublicOrigin, NativeApp: native}, &store.Pool{})
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	mux := http.NewServeMux()
	svc.RegisterRoutes(mux)
	return mux
}

func TestNativeAssociationFiles_NameOnlyTheConfiguredApp(t *testing.T) {
	t.Parallel()
	second := strings.Repeat("0F:", 31) + "0F"
	handler := newNativeRoutes(t, config.NativeAppConfig{
		Enabled: true, IOSAppID: nativeTestIOSAppID, AndroidCertSHA256: []string{nativeTestCert, second},
	})
	for path, want := range map[string]string{
		"/.well-known/apple-app-site-association": `{"webcredentials":{"apps":["` + nativeTestIOSAppID + `"]}}`,
		"/.well-known/assetlinks.json": `[{"relation":["delegate_permission/common.handle_all_urls"],"target":{"namespace":"android_app",` +
			`"package_name":"vn.aboutme.app","sha256_cert_fingerprints":["` + nativeTestCert + `","` + second + `"]}}]`,
	} {
		rec := serveNative(t, handler, nativeCall{method: http.MethodGet, path: path})
		var got, expected any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("%s: body %q: %v", path, rec.Body, err)
		}
		if err := json.Unmarshal([]byte(want), &expected); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK || !reflect.DeepEqual(got, expected) {
			t.Errorf("%s = %d %s, want 200 %s", path, rec.Code, rec.Body, want)
		}
		if rec.Header().Get("Content-Type") != "application/json" || rec.Header().Get("Cache-Control") != "public, max-age=3600" {
			t.Errorf("%s headers = %v", path, rec.Header())
		}
		if post := serveNative(t, handler, nativeCall{method: http.MethodPost, path: path}); post.Code != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, want 405", path, post.Code)
		}
	}
}

func TestNativeAssociationFiles_AreAbsentForAnUnsetPlatform(t *testing.T) {
	t.Parallel()
	const apple, android = "/.well-known/apple-app-site-association", "/.well-known/assetlinks.json"
	for name, tc := range map[string]struct {
		native        config.NativeAppConfig
		apple, assets int
	}{
		"off":          {config.NativeAppConfig{IOSAppID: nativeTestIOSAppID, AndroidCertSHA256: []string{nativeTestCert}}, 404, 404},
		"ios only":     {config.NativeAppConfig{Enabled: true, IOSAppID: nativeTestIOSAppID}, 200, 404},
		"android only": {config.NativeAppConfig{Enabled: true, AndroidCertSHA256: []string{nativeTestCert}}, 404, 200},
	} {
		handler := newNativeRoutes(t, tc.native)
		if got := serveNative(t, handler, nativeCall{method: http.MethodGet, path: apple}); got.Code != tc.apple {
			t.Errorf("%s: Apple file = %d, want %d", name, got.Code, tc.apple)
		}
		if got := serveNative(t, handler, nativeCall{method: http.MethodGet, path: android}); got.Code != tc.assets {
			t.Errorf("%s: Android file = %d, want %d", name, got.Code, tc.assets)
		}
	}
}

func TestNativeCallback_AnswersInBothLanguagesAndEchoesNothing(t *testing.T) {
	t.Parallel()
	handler := newNativeRoutes(t, config.NativeAppConfig{Enabled: true, IOSAppID: nativeTestIOSAppID})
	rec := serveNative(t, handler, nativeCall{
		method: http.MethodGet, path: auth.NativeCallbackPath + "?code=amnc_marker&state=marker&error=marker",
	})
	if rec.Code != http.StatusBadRequest || rec.Header().Get("Location") != "" {
		t.Fatalf("callback = %d %v, want 400 without a redirect", rec.Code, rec.Header())
	}
	if rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" || rec.Header().Get("Referrer-Policy") != "no-referrer" ||
		!strings.Contains(rec.Header().Get("Cache-Control"), "no-store") {
		t.Errorf("callback headers = %v", rec.Header())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "đăng nhập lại") || !strings.Contains(body, "sign in again") || strings.Contains(body, "marker") {
		t.Errorf("callback body = %q", body)
	}
}

func TestNativeRoutes_AreAbsentWhileTheFeatureIsOff(t *testing.T) {
	t.Parallel()
	handler := newNativeRoutes(t, config.NativeAppConfig{IOSAppID: nativeTestIOSAppID})
	for _, call := range []nativeCall{
		{method: http.MethodGet, path: auth.NativeAuthorizationPath},
		{method: http.MethodPost, path: auth.NativeAuthorizationPath},
		{method: http.MethodPost, path: auth.NativeTokenPath},
		{method: http.MethodPost, path: auth.NativeRefreshPath},
		{method: http.MethodPost, path: auth.NativeReauthPath},
		{method: http.MethodGet, path: auth.NativeCallbackPath},
	} {
		if rec := serveNative(t, handler, call); rec.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", call.method, call.path, rec.Code)
		}
	}
}

func TestNativeBearer_IsRefusedWhileTheFeatureIsOff(t *testing.T) {
	t.Parallel()
	handler := newNativeRoutes(t, config.NativeAppConfig{IOSAppID: nativeTestIOSAppID})
	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, auth.MePath, nil)
	req.Header = nativeBearer("amna_" + strings.Repeat("A", 43))
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /me = %d, want 401 before any lookup", rec.Code)
	}
}
