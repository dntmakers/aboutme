package auth_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
)

func (e *nativeEnv) requireCurrentPairs(t *testing.T, sessionID uuid.UUID, want int) {
	t.Helper()
	if n := e.count(t, `SELECT count(*) FROM native_session_tokens WHERE session_id = $1 AND superseded_at IS NULL`, sessionID); n != want {
		t.Fatalf("current pairs = %d, want %d", n, want)
	}
}

func (e *nativeEnv) requireRefusedRefresh(t *testing.T, token string) {
	t.Helper()
	requireNativeError(t, e.refresh(t, token), http.StatusUnauthorized, "native_session_ended")
}

func TestNativeRefresh_CurrentTokenRotatesThePair(t *testing.T) {
	e := newNativeEnv(t)
	first := e.signInApp(t, e.newAccount(t))
	e.clk.Advance(14 * time.Minute)
	rec := e.refresh(t, first.RefreshToken)
	second := decodeNative[nativePair](t, rec, http.StatusOK)
	if second.AccessToken == first.AccessToken || second.RefreshToken == first.RefreshToken ||
		second.SessionID != first.SessionID || second.UserID != first.UserID ||
		!second.SessionExpiresAt.Equal(first.SessionExpiresAt) || !second.AccessExpiresAt.Equal(e.clk.Now().Add(15*time.Minute)) {
		t.Fatalf("refreshed tokens = %+v, before %+v", second, first)
	}
	if len(rec.Header().Values("Set-Cookie")) != 0 {
		t.Fatal("refresh set a cookie")
	}
	row, err := e.q.GetSessionByID(t.Context(), first.SessionID)
	if err != nil || !row.LastSeenAt.Equal(e.clk.Now()) {
		t.Fatalf("last_seen_at = %v (%v), want the refresh time", row.LastSeenAt, err)
	}
	e.requireCurrentPairs(t, first.SessionID, 1)
	e.requireAccess(t, first.AccessToken)
	e.requireAccess(t, second.AccessToken)
	e.clk.Advance(time.Minute)
	e.requireNoAccess(t, first.AccessToken)
	e.requireAccess(t, second.AccessToken)
}

func (e *nativeEnv) requireLiveNativeSession(t *testing.T, sessionID uuid.UUID) {
	t.Helper()
	row, err := e.q.GetSessionByID(t.Context(), sessionID)
	if err != nil || auth.RequireLiveSession(row, e.clk.Now()) != nil {
		t.Fatalf("native session revoked at %v (%v), want it live", row.RevokedAt, err)
	}
}

func TestNativeRefresh_LostResponseIsRepeatedSafely(t *testing.T) {
	e := newNativeEnv(t)
	first := e.signInApp(t, e.newAccount(t))
	lost := make([]nativePair, 0, 3)
	for range 3 {
		lost = append(lost, e.mustRefresh(t, first.RefreshToken))
	}
	received := e.mustRefresh(t, first.RefreshToken)
	for _, pair := range lost {
		e.requireNoAccess(t, pair.AccessToken)
	}
	e.requireCurrentPairs(t, first.SessionID, 1)
	e.requireAccess(t, received.AccessToken)
	next := e.mustRefresh(t, received.RefreshToken)
	e.requireAccess(t, next.AccessToken)
}

func TestNativeRefresh_AnyRetiredTokenEndsTheSession(t *testing.T) {
	e := newNativeEnv(t)
	for name, retired := range map[string]func(t *testing.T, first nativePair) (token string, latest nativePair){
		"a pair discarded by a repeat": func(t *testing.T, first nativePair) (string, nativePair) {
			discarded := e.mustRefresh(t, first.RefreshToken)
			return discarded.RefreshToken, e.mustRefresh(t, first.RefreshToken)
		},
		"a discarded pair after its replacement was used": func(t *testing.T, first nativePair) (string, nativePair) {
			discarded := e.mustRefresh(t, first.RefreshToken)
			latest := e.mustRefresh(t, first.RefreshToken)
			e.requireAccess(t, latest.AccessToken)
			return discarded.RefreshToken, latest
		},
		"a pair two rotations old": func(t *testing.T, first nativePair) (string, nativePair) {
			return first.RefreshToken, e.mustRefresh(t, e.mustRefresh(t, first.RefreshToken).RefreshToken)
		},
	} {
		t.Run(name, func(t *testing.T) {
			token, latest := retired(t, e.signInApp(t, e.newAccount(t)))
			e.requireLiveNativeSession(t, latest.SessionID)
			e.requireRefusedRefresh(t, token)
			e.requireSessionEnded(t, latest)
		})
	}
}

func TestNativeRefresh_ReuseAfterTheSuccessorWasUsedEndsTheSession(t *testing.T) {
	e := newNativeEnv(t)
	for name, use := range map[string]func(nativePair) nativePair{
		"access token": func(successor nativePair) nativePair {
			e.requireAccess(t, successor.AccessToken)
			return successor
		},
		"refresh token": func(successor nativePair) nativePair {
			return e.mustRefresh(t, successor.RefreshToken)
		},
	} {
		t.Run(name, func(t *testing.T) {
			first := e.signInApp(t, e.newAccount(t))
			latest := use(e.mustRefresh(t, first.RefreshToken))
			e.requireRefusedRefresh(t, first.RefreshToken)
			e.requireSessionEnded(t, latest)
			e.requireNoAccess(t, first.AccessToken)
		})
	}
}

func TestNativeRefresh_StolenToken(t *testing.T) {
	e := newNativeEnv(t)
	t.Run("the thief refreshes and uses it first", func(t *testing.T) {
		owner := e.signInApp(t, e.newAccount(t))
		thief := e.mustRefresh(t, owner.RefreshToken)
		e.requireAccess(t, thief.AccessToken)
		e.requireRefusedRefresh(t, owner.RefreshToken)
		e.requireSessionEnded(t, thief)
	})
	t.Run("the thief refreshes first but never uses it", func(t *testing.T) {
		owner := e.signInApp(t, e.newAccount(t))
		thief := e.mustRefresh(t, owner.RefreshToken)
		next := e.mustRefresh(t, owner.RefreshToken)
		e.requireNoAccess(t, thief.AccessToken)
		e.requireAccess(t, next.AccessToken)
		e.requireRefusedRefresh(t, thief.RefreshToken)
		e.requireSessionEnded(t, next)
	})
	t.Run("the thief keeps refreshing for days before the owner returns", func(t *testing.T) {
		owner := e.signInApp(t, e.newAccount(t))
		thief := e.mustRefresh(t, owner.RefreshToken)
		for range 9 {
			e.requireAccess(t, thief.AccessToken)
			e.clk.Advance(24 * time.Hour)
			thief = e.mustRefresh(t, thief.RefreshToken)
		}
		e.requireAccess(t, thief.AccessToken)
		e.requireRefusedRefresh(t, owner.RefreshToken)
		e.requireSessionEnded(t, thief)
	})
	t.Run("the thief displaces the owner's unused pair", func(t *testing.T) {
		stolen := e.signInApp(t, e.newAccount(t))
		owner := e.mustRefresh(t, stolen.RefreshToken)
		thief := e.mustRefresh(t, stolen.RefreshToken)
		e.requireAccess(t, thief.AccessToken)
		e.requireNoAccess(t, owner.AccessToken)
		e.requireRefusedRefresh(t, owner.RefreshToken)
		e.requireSessionEnded(t, thief)
	})
	t.Run("the owner refreshes first", func(t *testing.T) {
		owner := e.signInApp(t, e.newAccount(t))
		next := e.mustRefresh(t, owner.RefreshToken)
		e.requireAccess(t, next.AccessToken)
		e.requireRefusedRefresh(t, owner.RefreshToken)
		e.requireSessionEnded(t, next)
	})
}

func TestNativeRefresh_RefusesUnknownMalformedAndDeadSessions(t *testing.T) {
	e := newNativeEnv(t)
	for name, token := range map[string]string{
		"unknown": "amnr_" + nativeRandomText(t), "malformed": "amnr_x", "assistant token": "amrt_" + nativeRandomText(t), "other prefix": nativeRandomText(t),
	} {
		t.Run(name, func(t *testing.T) { e.requireRefusedRefresh(t, token) })
	}
	t.Run("access token", func(t *testing.T) {
		pair := e.signInApp(t, e.newAccount(t))
		e.requireRefusedRefresh(t, pair.AccessToken)
		e.requireAccess(t, pair.AccessToken)
	})
	for name, update := range map[string]string{
		"revoked":         `UPDATE sessions SET revoked_at = $2 WHERE id = $1`,
		"idle":            `UPDATE sessions SET last_seen_at = $2::timestamptz - interval '31 days' WHERE id = $1`,
		"absolute expiry": `UPDATE sessions SET absolute_expires_at = $2 WHERE id = $1`,
		"epoch": `UPDATE users SET auth_epoch = auth_epoch + 1
			WHERE id = (SELECT user_id FROM sessions WHERE id = $1) AND $2::timestamptz IS NOT NULL`,
	} {
		t.Run(name, func(t *testing.T) {
			pair := e.signInApp(t, e.newAccount(t))
			e.exec(t, update, pair.SessionID, e.clk.Now())
			e.requireRefusedRefresh(t, pair.RefreshToken)
		})
	}
}

func TestNativeRefresh_ConcurrentUseLeavesOneUsablePair(t *testing.T) {
	e := newNativeEnv(t)
	first := e.signInApp(t, e.newAccount(t))
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { results <- e.refresh(t, first.RefreshToken) }()
	}
	answers := []*httptest.ResponseRecorder{<-results, <-results}
	usable := 0
	for _, rec := range answers {
		var body struct {
			Data nativePair `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("concurrent refresh = %d (%s), want 200", rec.Code, rec.Body)
		}
		if n := e.count(t, `SELECT count(*) FROM native_session_tokens WHERE superseded_at IS NULL AND refresh_digest = $1`,
			sessionTokenHash(body.Data.RefreshToken)); n == 1 {
			usable++
			e.requireAccess(t, body.Data.AccessToken)
		}
	}
	if usable != 1 {
		t.Fatalf("usable pairs = %d, want 1", usable)
	}
	e.requireCurrentPairs(t, first.SessionID, 1)
	e.requireLiveNativeSession(t, first.SessionID)
}

func TestNativeRefresh_LimitsEachSession(t *testing.T) {
	e := newNativeEnv(t)
	account := e.newAccount(t)
	limited, other := e.signInApp(t, account), e.signInApp(t, account)
	for range 10 {
		limited = e.mustRefresh(t, limited.RefreshToken)
	}
	rec := e.refresh(t, limited.RefreshToken)
	requireNativeError(t, rec, http.StatusTooManyRequests, "rate_limited")
	if wait, err := strconv.Atoi(rec.Header().Get("Retry-After")); err != nil || wait < 1 || wait > 60 {
		t.Fatalf("Retry-After = %q", rec.Header().Get("Retry-After"))
	}
	e.mustRefresh(t, other.RefreshToken)
	e.requireAccess(t, limited.AccessToken)
	e.clk.Advance(time.Minute + time.Second)
	e.mustRefresh(t, limited.RefreshToken)
}

func TestNativeRefresh_TheLimitNeverDelaysReuseDetection(t *testing.T) {
	e := newNativeEnv(t)
	owner := e.signInApp(t, e.newAccount(t))
	thief := owner
	for range 10 {
		thief = e.mustRefresh(t, thief.RefreshToken)
	}
	requireNativeError(t, e.refresh(t, thief.RefreshToken), http.StatusTooManyRequests, "rate_limited")
	e.requireRefusedRefresh(t, owner.RefreshToken)
	e.requireSessionEnded(t, thief)
}

func TestNativeAccess_EndsAtItsExpiryAndNeverOutlivesTheSession(t *testing.T) {
	e := newNativeEnv(t)
	pair := e.signInApp(t, e.newAccount(t))
	e.clk.Advance(15*time.Minute - time.Microsecond)
	e.requireAccess(t, pair.AccessToken)
	e.clk.Advance(time.Microsecond)
	e.requireNoAccess(t, pair.AccessToken)

	end := e.clk.Now().Add(5 * time.Minute)
	e.exec(t, `UPDATE sessions SET absolute_expires_at = $2 WHERE id = $1`, pair.SessionID, end)
	last := e.mustRefresh(t, pair.RefreshToken)
	if !last.AccessExpiresAt.Equal(end) || !last.SessionExpiresAt.Equal(end) {
		t.Fatalf("access ends %v, session ends %v, want both %v", last.AccessExpiresAt, last.SessionExpiresAt, end)
	}
	e.clk.Advance(5 * time.Minute)
	e.requireNoAccess(t, last.AccessToken)
	e.requireRefusedRefresh(t, last.RefreshToken)
}

func TestNativeAccess_FirstRequestRecordsUse(t *testing.T) {
	e := newNativeEnv(t)
	pair := e.signInApp(t, e.newAccount(t))
	const unused = `SELECT count(*) FROM native_session_tokens WHERE session_id = $1 AND used_at IS NULL`
	if n := e.count(t, unused, pair.SessionID); n != 1 {
		t.Fatalf("unused pairs before a request = %d, want 1", n)
	}
	e.requireAccess(t, pair.AccessToken)
	if n := e.count(t, unused, pair.SessionID); n != 0 {
		t.Fatalf("unused pairs after a request = %d, want 0", n)
	}
}

func TestNativeRefresh_KeepsOnlyWhatReuseDetectionNeeds(t *testing.T) {
	e := newNativeEnv(t)
	first := e.signInApp(t, e.newAccount(t))
	e.mustRefresh(t, first.RefreshToken)
	current := e.mustRefresh(t, first.RefreshToken)
	const rows = `SELECT count(*) FROM native_session_tokens WHERE session_id = $1`
	const withAccess = rows + ` AND access_digest IS NOT NULL`
	if all, access := e.count(t, rows, first.SessionID), e.count(t, withAccess, first.SessionID); all != 3 || access != 2 {
		t.Fatalf("pairs = %d with %d access digests, want 3 with 2: the discarded pair opens nothing", all, access)
	}
	e.requireAccess(t, first.AccessToken)
	e.clk.Advance(15 * time.Minute)
	e.mustRefresh(t, current.RefreshToken)
	if all, access := e.count(t, rows, first.SessionID), e.count(t, withAccess, first.SessionID); all != 4 || access != 1 {
		t.Fatalf("pairs = %d with %d access digests, want 4 with 1", all, access)
	}
}

func TestNativeRefresh_BoundsTheRetainedPairs(t *testing.T) {
	e := newNativeEnv(t)
	const setGeneration = `UPDATE native_session_tokens SET generation = $2 WHERE session_id = $1 AND superseded_at IS NULL`
	const last = `SELECT generation FROM native_session_tokens WHERE session_id = $1 AND superseded_at IS NULL`

	first := e.signInApp(t, e.newAccount(t))
	e.exec(t, setGeneration, first.SessionID, 9998)
	e.mustRefresh(t, first.RefreshToken)
	pair := e.mustRefresh(t, first.RefreshToken)
	if generation := e.count(t, last, pair.SessionID); generation != 10000 {
		t.Fatalf("generation = %d, want 10000: a repeat counts too", generation)
	}
	e.requireAccess(t, pair.AccessToken)
	e.requireRefusedRefresh(t, pair.RefreshToken)
	e.requireSessionEnded(t, pair)
}

func TestNativeRefresh_LostResponseCanBeRepeatedDaysLater(t *testing.T) {
	e := newNativeEnv(t)
	first := e.signInApp(t, e.newAccount(t))
	e.mustRefresh(t, first.RefreshToken)
	e.clk.Advance(8 * 24 * time.Hour)
	e.mustRefresh(t, first.RefreshToken)
	again := e.mustRefresh(t, first.RefreshToken)
	e.requireAccess(t, again.AccessToken)
}

func TestNativeRefresh_IgnoresCookies(t *testing.T) {
	e := newNativeEnv(t)
	pair := e.signInApp(t, e.newAccount(t))
	other := e.newAccount(t)
	call := nativePost(auth.NativeRefreshPath, refreshBody(pair.RefreshToken))
	call.cookie = other.cookie
	if got := decodeNative[nativePair](t, e.do(t, call), http.StatusOK); got.UserID != pair.UserID {
		t.Fatal("refresh used the cookie's account")
	}
}
