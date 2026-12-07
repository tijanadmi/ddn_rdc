package preparationsave

import (
	"errors"
	"testing"
)

func TestSaveIntegrationOptIn(t *testing.T) {
	for _, tc := range []struct {
		name     string
		suite    Suite
		override string
		value    string
		ok       bool
		skipped  bool
	}{
		{"repository", Repository, "", "", true, false},
		{"http", HTTP, "", "", true, false},
		{"no Oracle opt-in", Repository, "TIS_ORACLE_TEST", "0", false, true},
		{"no save opt-in", Repository, "TIS_ORACLE_TEST_PREP_SAVE", "0", false, true},
		{"no suite opt-in", HTTP, "TIS_ORACLE_TEST_PREP_SAVE_HTTP", "0", false, true},
		{"both suites", Repository, "TIS_ORACLE_TEST_PREP_SAVE_HTTP", "1", false, false},
		{"wrong month", HTTP, "TIS_ORACLE_TEST_PREP_SAVE_PERIOD", "2099-06", false, false},
		{"wrong host", HTTP, "TIS_ORACLE_TEST_LOCK_TARGET", "production", false, false},
		{"invalid run ID", Repository, "TIS_ORACLE_TEST_PREP_SAVE_RUN_ID", "20260230000000", false, false},
		{"unknown user", Repository, "TIS_ORACLE_TEST_USERNAME", "other", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TIS_ORACLE_TEST", "1")
			t.Setenv("TIS_ORACLE_TEST_PREP_SAVE", "1")
			t.Setenv("TIS_ORACLE_TEST_PREP_SAVE_REPOSITORY", "0")
			t.Setenv("TIS_ORACLE_TEST_PREP_SAVE_HTTP", "0")
			t.Setenv("TIS_ORACLE_TEST_PREP_SAVE_"+string(tc.suite), "1")
			period := "2099-06"
			if tc.suite == HTTP {
				period = "2099-07"
			}
			t.Setenv("TIS_ORACLE_TEST_PREP_SAVE_PERIOD", period)
			t.Setenv("TIS_ORACLE_TEST_LOCK_TARGET", "EMSDB19CTEST")
			t.Setenv("TIS_ORACLE_TEST_USERNAME", "tijana.dmitrovic")
			t.Setenv("TIS_ORACLE_TEST_PREP_SAVE_RUN_ID", "20261207173500")
			if tc.override != "" {
				t.Setenv(tc.override, tc.value)
			}

			cfg, err := ReadConfig(tc.suite)
			if (err == nil) != tc.ok || errors.Is(err, ErrOptInRequired) != tc.skipped {
				t.Fatalf("unexpected preflight result: %v", err)
			}
			if tc.ok && cfg.Period != period {
				t.Fatalf("got period %q, want %q", cfg.Period, period)
			}
		})
	}
}
