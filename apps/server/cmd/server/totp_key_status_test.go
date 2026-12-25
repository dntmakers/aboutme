package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"danny.vn/aboutme/apps/server/internal/secondfactor"
)

func TestTOTPKeyStatus_ClosedOutput(t *testing.T) {
	t.Parallel()
	previous := "tk1_IGfWZJe_8w6pkQMZQQ96Bg"
	for _, test := range []struct {
		name   string
		status secondfactor.TOTPKeyStatus
		want   string
	}{
		{
			"no previous key",
			secondfactor.TOTPKeyStatus{ActiveKeyID: "tk1_t0FlWyjQnyTqF7sRwJ3dpg"},
			`{"success":true,"activeKeyId":"tk1_t0FlWyjQnyTqF7sRwJ3dpg","previousKeyId":null,"credentialsOffActive":0,"enrollmentsOffActive":0}` + "\n",
		},
		{
			"two keys with rows off active",
			secondfactor.TOTPKeyStatus{ActiveKeyID: "tk1_t0FlWyjQnyTqF7sRwJ3dpg", PreviousKeyID: &previous, CredentialsOffActive: 3, EnrollmentsOffActive: 2},
			`{"success":true,"activeKeyId":"tk1_t0FlWyjQnyTqF7sRwJ3dpg","previousKeyId":"tk1_IGfWZJe_8w6pkQMZQQ96Bg","credentialsOffActive":3,"enrollmentsOffActive":2}` + "\n",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			err := reportTOTPKeyStatus(context.Background(), &out, func(context.Context) (secondfactor.TOTPKeyStatus, error) { return test.status, nil })
			if err != nil || out.String() != test.want {
				t.Fatalf("reportTOTPKeyStatus() = %q, %v, want %q", out.String(), err, test.want)
			}
		})
	}
}

func TestTOTPKeyStatus_FailureEmitsNoCounts(t *testing.T) {
	t.Parallel()
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	for name, read := range map[string]func(context.Context) (secondfactor.TOTPKeyStatus, error){
		"query failure": func(context.Context) (secondfactor.TOTPKeyStatus, error) {
			return secondfactor.TOTPKeyStatus{ActiveKeyID: "private"}, errors.New("private")
		},
		"canceled": func(ctx context.Context) (secondfactor.TOTPKeyStatus, error) {
			return secondfactor.TOTPKeyStatus{}, ctx.Err()
		},
		"negative credentials": func(context.Context) (secondfactor.TOTPKeyStatus, error) {
			return secondfactor.TOTPKeyStatus{CredentialsOffActive: -1}, nil
		},
		"negative enrollments": func(context.Context) (secondfactor.TOTPKeyStatus, error) {
			return secondfactor.TOTPKeyStatus{EnrollmentsOffActive: -1}, nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			err := reportTOTPKeyStatus(canceled, &out, read)
			if err == nil || err.Error() != "totp-key-status failed" || out.Len() != 0 {
				t.Fatalf("reportTOTPKeyStatus() = %q, %v, want the fixed failure and no output", out.String(), err)
			}
		})
	}
	err := reportTOTPKeyStatus(context.Background(), statusBrokenWriter{}, func(context.Context) (secondfactor.TOTPKeyStatus, error) {
		return secondfactor.TOTPKeyStatus{}, nil
	})
	if err == nil || err.Error() != "totp-key-status failed" {
		t.Fatalf("writer failure = %v", err)
	}
}

func TestTOTPKeyStatus_UsageAndReducedConfiguration(t *testing.T) {
	t.Parallel()
	var exit accountDeleteExitError
	if err := runTOTPKeyStatus([]string{"extra"}); !errors.As(err, &exit) || exit.code != 2 || exit.message != "usage: server totp-key-status" {
		t.Fatalf("usage = %v", err)
	}
	const sentinel = "not-a-valid-totp-key-sentinel"
	for name, values := range map[string]map[string]string{
		"empty":            {},
		"missing database": {"TOTP_ACTIVE_KEY": testTOTPActiveKey},
		"missing key":      {"DATABASE_URL": "postgres://user:pass@127.0.0.1:1/aboutme"},
		"malformed key":    {"DATABASE_URL": "postgres://user:pass@127.0.0.1:1/aboutme", "TOTP_ACTIVE_KEY": sentinel},
		"repeated key":     {"DATABASE_URL": "postgres://user:pass@127.0.0.1:1/aboutme", "TOTP_ACTIVE_KEY": testTOTPActiveKey, "TOTP_PREVIOUS_KEY": testTOTPActiveKey},
		"unreachable":      {"DATABASE_URL": "postgres://user:pass@127.0.0.1:1/aboutme", "TOTP_ACTIVE_KEY": testTOTPActiveKey},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			err := executeTOTPKeyStatus(context.Background(), func(key string) string { return values[key] }, &out)
			if err == nil || err.Error() != "totp-key-status failed" || out.Len() != 0 || strings.Contains(err.Error(), sentinel) {
				t.Fatalf("executeTOTPKeyStatus() = %q, %v, want the fixed failure and no output", out.String(), err)
			}
		})
	}
}
