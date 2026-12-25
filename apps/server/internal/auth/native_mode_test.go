package auth_test

import (
	"net/http"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
)

type nativeDevice struct {
	ID      uuid.UUID `json:"id"`
	Client  string    `json:"client"`
	UA      *string   `json:"ua"`
	Current bool      `json:"current"`
}

func TestNativeMode_AValidTokenWorksWithoutCSRFOrOrigin(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	other := e.signInApp(t, account)
	call := nativeCall{
		method: http.MethodDelete, path: auth.SessionsPath + "/" + other.SessionID.String(),
		header: nativeBearer(pair.AccessToken), origin: "https://attacker.example",
	}
	if rec := e.do(t, call); rec.Code != http.StatusNoContent {
		t.Fatalf("DELETE a session with a native token = %d (%s), want 204", rec.Code, rec.Body)
	}
	e.requireSessionEnded(t, other)
	e.requireAccess(t, pair.AccessToken)

	logout := nativeCall{method: http.MethodPost, path: auth.LogoutPath, body: "x", header: nativeBearer(pair.AccessToken)}
	logout.header.Set("Content-Type", "text/plain")
	if rec := e.do(t, logout); rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("logout with a text body = %d, want the media type rule kept", rec.Code)
	}
	e.requireAccess(t, pair.AccessToken)
}

func TestNativeMode_ASessionCookieBesideTheHeaderIsRefused(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	for name, call := range map[string]nativeCall{
		"both valid":        {cookie: account.cookie, header: nativeBearer(pair.AccessToken)},
		"unknown cookie":    {cookie: "x", header: nativeBearer(pair.AccessToken)},
		"valid cookie only": {cookie: account.cookie, header: nativeBearer("amna_" + nativeRandomText(t))},
	} {
		t.Run(name, func(t *testing.T) {
			call.method, call.path = http.MethodGet, auth.MePath
			rec := e.do(t, call)
			requireNativeError(t, rec, http.StatusUnauthorized, "session_required")
			if rec.Header().Get("WWW-Authenticate") != "Bearer" || len(rec.Header().Values("Set-Cookie")) != 0 {
				t.Fatalf("headers = %v, want a Bearer challenge and no cookie", rec.Header())
			}
		})
	}
}

func TestNativeMode_AMalformedHeaderNeverFallsBackToTheCookie(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	for name, values := range map[string][]string{
		"empty": {""}, "scheme only": {"Bearer"}, "empty token": {"Bearer "}, "lower case scheme": {"bearer " + pair.AccessToken},
		"other scheme": {"Basic " + pair.AccessToken}, "no scheme": {pair.AccessToken}, "two spaces": {"Bearer  " + pair.AccessToken},
		"trailing space": {"Bearer " + pair.AccessToken + " "}, "two headers": {"Bearer " + pair.AccessToken, "Bearer " + pair.AccessToken},
		"refresh token": {"Bearer " + pair.RefreshToken}, "assistant token": {"Bearer amat_" + nativeRandomText(t)},
	} {
		t.Run(name, func(t *testing.T) {
			for _, cookie := range []string{"", account.cookie} {
				read := nativeCall{method: http.MethodGet, path: auth.MePath, cookie: cookie, header: http.Header{"Authorization": values}}
				requireNativeError(t, e.do(t, read), http.StatusUnauthorized, "session_required")
				write := nativeCall{
					method: http.MethodPost, path: auth.LogoutPath, cookie: cookie, csrf: csrfTokenFor(account.sess),
					origin: testPublicOrigin, header: http.Header{"Authorization": values},
				}
				requireNativeError(t, e.do(t, write), http.StatusUnauthorized, "session_required")
			}
		})
	}
	if rowRevokedAt(t, account.sess.ID) != nil {
		t.Fatal("a refused request ended the browser session")
	}
	e.requireAccess(t, pair.AccessToken)
}

func TestNativeMode_CookieRequestsAlwaysPassCSRF(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	native, err := e.q.GetSessionByID(t.Context(), pair.SessionID)
	if err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]nativeCall{
		"no token":                 {origin: testPublicOrigin},
		"no origin":                {csrf: csrfTokenFor(account.sess)},
		"foreign origin":           {csrf: csrfTokenFor(account.sess), origin: "https://attacker.example"},
		"the native session token": {csrf: csrfTokenFor(native), origin: testPublicOrigin},
	} {
		t.Run(name, func(t *testing.T) {
			call.method, call.path, call.cookie = http.MethodPost, auth.LogoutPath, account.cookie
			requireNativeError(t, e.do(t, call), http.StatusForbidden, "csrf_rejected")
		})
	}
	if rowRevokedAt(t, account.sess.ID) != nil {
		t.Fatal("a forged logout ended the session")
	}
}

func TestNativeMode_ACookieValueCannotReachANativeSession(t *testing.T) {
	e := newNativeEnv(t)
	pair := e.signInApp(t, e.newAccount(t))
	for name, cookie := range map[string]string{"access": pair.AccessToken, "refresh": pair.RefreshToken, "session ID": pair.SessionID.String()} {
		t.Run(name, func(t *testing.T) {
			requireNativeError(t, e.do(t, nativeCall{method: http.MethodGet, path: auth.MePath, cookie: cookie}), http.StatusUnauthorized, "session_required")
		})
	}
}

func TestNativeMode_SignOutEndsOnlyTheAppAndSetsNoCookie(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	rec := e.do(t, nativeCall{method: http.MethodPost, path: auth.LogoutPath, header: nativeBearer(pair.AccessToken)})
	if rec.Code != http.StatusNoContent || len(rec.Header().Values("Set-Cookie")) != 0 || rec.Header().Get("Clear-Site-Data") != "" {
		t.Fatalf("sign out = %d %v, want 204 without cookies or Clear-Site-Data", rec.Code, rec.Header())
	}
	e.requireSessionEnded(t, pair)
	if rowRevokedAt(t, account.sess.ID) != nil {
		t.Fatal("the app's sign out ended the browser session")
	}
}

func TestNativeMode_CookieOnlyOperationsIgnoreTheHeader(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	path := auth.MeIdentitiesPath + "/" + uuid.NewString()
	alone := nativeCall{method: http.MethodDelete, path: path, header: nativeBearer(pair.AccessToken)}
	requireNativeError(t, e.do(t, alone), http.StatusUnauthorized, "session_required")
	withCookie := alone
	withCookie.cookie, withCookie.origin = account.cookie, testPublicOrigin
	requireNativeError(t, e.do(t, withCookie), http.StatusForbidden, "csrf_rejected")
}

func TestNativeDevices_NameTheClient(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	pair := e.signInApp(t, account)
	want := map[uuid.UUID]string{account.sess.ID: "browser", pair.SessionID: "native"}
	for current, call := range map[uuid.UUID]nativeCall{
		account.sess.ID: {cookie: account.cookie},
		pair.SessionID:  {header: nativeBearer(pair.AccessToken)},
	} {
		call.method, call.path = http.MethodGet, auth.SessionsPath
		devices := decodeNative[[]nativeDevice](t, e.do(t, call), http.StatusOK)
		if len(devices) != len(want) {
			t.Fatalf("devices = %+v, want %d", devices, len(want))
		}
		for _, device := range devices {
			if device.Client != want[device.ID] || device.Current != (device.ID == current) {
				t.Errorf("device = %+v, want client %q and current %v", device, want[device.ID], device.ID == current)
			}
			if device.ID == pair.SessionID && (device.UA == nil || *device.UA != nativeTestUserAgent) {
				t.Errorf("native device user agent = %v", device.UA)
			}
		}
	}
}
