package protocol_test

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type validator interface{ Validate() error }

func enumValues[T ~string](values []T) []string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, string(v))
	}
	return out
}

func TestEnums_AreClosed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		listed []string
		want   string
		make   func(string) validator
	}{
		{"Mode", enumValues(protocol.Modes()), "deploy rollback activate", func(s string) validator { return protocol.Mode(s) }},
		{"ObserverAction", enumValues(protocol.ObserverActions()), "keep replace", func(s string) validator { return protocol.ObserverAction(s) }},
		{"AuthorizationKind", enumValues(protocol.AuthorizationKinds()), "github ssh", func(s string) validator { return protocol.AuthorizationKind(s) }},
		{
			"Phase", enumValues(protocol.Phases()),
			"admitted prepared backed_up quiescent maintenance_proved host_applied rendered migrated started smoke ready_to_commit committed complete failed recovering",
			func(s string) validator { return protocol.Phase(s) },
		},
		{
			"Step", enumValues(protocol.Steps()),
			"prepare backup quiesce host_apply render migrate start switch_edge start_timers ban_add ban_remove activate",
			func(s string) validator { return protocol.Step(s) },
		},
		{
			"Outcome", enumValues(protocol.Outcomes()),
			"in_progress succeeded failed unknown manual_required aborted restored repaired",
			func(s string) validator { return protocol.Outcome(s) },
		},
		{"TerminalOutcome", enumValues(protocol.TerminalOutcomes()), "succeeded aborted restored repaired", func(s string) validator { return protocol.TerminalOutcome(s) }},
		{"Cleanup", enumValues(protocol.Cleanups()), "pending running done unknown", func(s string) validator { return protocol.Cleanup(s) }},
		{"RecoveryAction", enumValues(protocol.RecoveryActions()), "abort_unchanged restore_previous settle_repaired", func(s string) validator { return protocol.RecoveryAction(s) }},
		{"Check", enumValues(protocol.Checks()), "maintenance health ready headers ban unban", func(s string) validator { return protocol.Check(s) }},
		{"ChallengeState", enumValues(protocol.ChallengeStates()), "unavailable pending ready", func(s string) validator { return protocol.ChallengeState(s) }},
		{
			"Verb", enumValues(protocol.Verbs()),
			"status pause resume_polling attend submit challenge proof config_begin config_finish recover",
			func(s string) validator { return protocol.Verb(s) },
		},
		{
			"ErrorCode", enumValues(protocol.ErrorCodes()),
			"invalid_request not_enrolled stale not_paused owned not_owned config_open drift busy evidence_unavailable evidence_refused precondition egress unsafe_state internal",
			func(s string) validator { return protocol.ErrorCode(s) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := strings.Join(tc.listed, " "); got != tc.want {
				t.Errorf("values = %s, want %s", got, tc.want)
			}
			for _, value := range strings.Fields(tc.want) {
				if err := tc.make(value).Validate(); err != nil {
					t.Errorf("%s refused: %v", value, err)
				}
				for _, other := range []string{strings.ToUpper(value), value + " ", value + "\n", value[1:]} {
					if tc.make(other).Validate() == nil {
						t.Errorf("accepted %q", other)
					}
				}
			}
			if tc.make("").Validate() == nil {
				t.Error("accepted an empty value")
			}
		})
	}
}

func TestErrorCode_ExitMatchesTheReplyTable(t *testing.T) {
	special := map[protocol.ErrorCode]int{
		protocol.CodeInvalidRequest: 2, protocol.CodeBusy: 3, protocol.CodeEvidenceUnavailable: 3,
	}
	for _, code := range protocol.ErrorCodes() {
		want, ok := special[code]
		if !ok {
			want = 1
		}
		if got := code.Exit(); got != want {
			t.Errorf("%s exits %d, want %d", code, got, want)
		}
	}
}

func TestTag_Validate(t *testing.T) {
	for _, tag := range []protocol.Tag{"v0.0.0", "v0.9.8", "v1.10.100", "v999.999.999"} {
		if err := tag.Validate(); err != nil {
			t.Errorf("%s: %v", tag, err)
		}
	}
	for _, tag := range []protocol.Tag{
		"", "0.1.2", "v1", "v1.2", "v1.2.3.4", "v01.2.3", "v1.02.3", "v1.2.03", "v1000.0.0", "v0.1000.0",
		"v0.0.1000", "v-1.0.0", "v1.2.3-rc1", "V1.2.3", "v1.2.3\n", " v1.2.3", "v1.2.٣",
	} {
		if tag.Validate() == nil {
			t.Errorf("accepted %q", tag)
		}
	}
}

func TestTag_CompareIsNumeric(t *testing.T) {
	ordered := []protocol.Tag{"bad", "v0.0.0", "v0.0.999", "v0.1.0", "v0.9.8", "v0.10.0", "v0.999.999", "v1.0.0", "v2.0.0", "v10.0.0", "v999.999.999"}
	for i, a := range ordered {
		for j, b := range ordered {
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := a.Compare(b); got != want {
				t.Errorf("%s.Compare(%s) = %d, want %d", a, b, got, want)
			}
		}
	}
}

func TestTime_IsUTCSeconds(t *testing.T) {
	at := time.Date(2026, 12, 25, 8, 2, 3, 999, time.FixedZone("ICT", 7*3600))
	stamp := protocol.NewTime(at)
	if stamp != "2026-12-25T01:02:03Z" {
		t.Errorf("NewTime = %s", stamp)
	}
	if got, err := stamp.Instant(); err != nil || !got.Equal(at.Truncate(time.Second)) {
		t.Errorf("Instant = %s, %v", got, err)
	}
	for _, bad := range []protocol.Time{
		"", "2026-12-25", "2026-12-25T01:02:03", "2026-12-25T01:02:03+00:00", "2026-12-25T01:02:03.0Z",
		"2026-12-25T01:02:03z", "2026-02-29T00:00:00Z", "2026-12-25T24:00:00Z", "2026-12-25T01:02:60Z",
		"2026-12-25T1:02:03Z", "2026-12-25T01:02:03,5Z",
	} {
		if bad.Validate() == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestValues_RefuseOtherSpellings(t *testing.T) {
	hex := strings.Repeat("ab", 32)
	for _, good := range []validator{
		protocol.Hash("sha256:" + hex), protocol.SHA(hex[:40]), protocol.UUID("9b2c1d3e-4f50-4a6b-8c7d-0e1f2a3b4c5d"),
		protocol.FileMode("0644"), protocol.ID(1), protocol.ID(protocol.MaxInteger),
		protocol.IPv4("1.1.1.1"), protocol.IPv4("223.255.255.255"),
	} {
		if err := good.Validate(); err != nil {
			t.Errorf("%T %v: %v", good, good, err)
		}
	}
	for _, bad := range []validator{
		protocol.Hash(hex), protocol.Hash("sha256:" + strings.ToUpper(hex)), protocol.Hash("sha256:" + hex[1:]), protocol.Hash("sha256:" + hex + "\n"),
		protocol.SHA(hex[:39]), protocol.SHA(hex[:41]), protocol.SHA(strings.ToUpper(hex[:40])),
		protocol.UUID("9B2C1D3E-4F50-4A6B-8C7D-0E1F2A3B4C5D"), protocol.UUID("9b2c1d3e-4f50-1a6b-8c7d-0e1f2a3b4c5d"),
		protocol.UUID("9b2c1d3e-4f50-4a6b-cc7d-0e1f2a3b4c5d"), protocol.UUID("9b2c1d3e4f504a6b8c7d0e1f2a3b4c5d"),
		protocol.FileMode("644"), protocol.FileMode("0888"), protocol.FileMode("00644"),
		protocol.ID(0), protocol.ID(protocol.MaxInteger + 1),
		protocol.IPv4(""), protocol.IPv4("1.1.1"), protocol.IPv4("01.1.1.1"), protocol.IPv4("1.1.1.1 "), protocol.IPv4("::ffff:1.1.1.1"),
		protocol.IPv4("2606:4700:4700::1111"), protocol.IPv4("0.0.0.0"), protocol.IPv4("10.1.2.3"), protocol.IPv4("100.64.0.1"),
		protocol.IPv4("127.0.0.1"), protocol.IPv4("169.254.1.1"), protocol.IPv4("172.31.255.255"), protocol.IPv4("192.0.0.1"),
		protocol.IPv4("192.0.2.1"), protocol.IPv4("192.168.1.1"), protocol.IPv4("198.19.0.1"), protocol.IPv4("198.51.100.1"),
		protocol.IPv4("203.0.113.1"), protocol.IPv4("224.0.0.1"), protocol.IPv4("240.0.0.1"), protocol.IPv4("255.255.255.255"),
	} {
		if bad.Validate() == nil {
			t.Errorf("accepted %T %v", bad, bad)
		}
	}
}

func TestToken_MatchesTheHostPatterns(t *testing.T) {
	binding := example[protocol.Binding](t, "Binding")
	token, err := protocol.Token(binding)
	if err != nil {
		t.Fatal(err)
	}
	if token != "N11tAQr0GI1tzsMD0o-n-5ctYFPSQPfUIjkL67RlUos" {
		t.Errorf("Token = %s", token)
	}
	for _, pattern := range []string{`^[A-Za-z0-9_-]{43}$`, `^[A-Za-z0-9_-]{42}[AEIMQUYcgkosw048]$`} {
		if !regexp.MustCompile(pattern).MatchString(token) {
			t.Errorf("%s does not match %s", token, pattern)
		}
	}
	binding.Generation++
	other, err := protocol.Token(binding)
	if err != nil || other == token {
		t.Errorf("another binding gives %s, %v", other, err)
	}
	if _, err := protocol.Token(protocol.Binding{}); err == nil {
		t.Error("Token accepted an invalid binding")
	}
}
