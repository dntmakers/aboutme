package config_test

import (
	"testing"

	"danny.vn/aboutme/apps/server/internal/config"
)

func TestLoad_ChangeReviewFlag(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]bool{"": false, " ": false, "false": false, " true ": true, "true": true} {
		vars := validDevEnv()
		vars["CHANGE_REVIEW_ENABLED"] = raw
		got, err := config.Load(env(vars))
		if err != nil || got.ChangeReviewEnabled != want {
			t.Fatalf("Load(%q).ChangeReviewEnabled = %t, error %v, want %t", raw, got.ChangeReviewEnabled, err, want)
		}
	}
	for _, raw := range []string{"yes-secret-sentinel", "TRUE", "1", "on"} {
		vars := validDevEnv()
		vars["CHANGE_REVIEW_ENABLED"] = raw
		_, err := config.Load(env(vars))
		if err == nil || err.Error() != "config: CHANGE_REVIEW_ENABLED must be true or false" {
			t.Fatalf("Load(%q) error = %v, want the variable name without the raw value", raw, err)
		}
	}
}
