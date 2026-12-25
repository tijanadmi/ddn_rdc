package preparationsave

import (
	"errors"
	"testing"
	"time"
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

func TestFixtureItemsIncludesPhysicalT4SupportRow(t *testing.T) {
	groups := []Group{
		{"2099-06-05T08:12:01", 1, "91"},
		{"2099-06-10T08:12:02", 2, "92"},
		{"2099-06-15T08:12:03", 3, "93"},
		{"2099-06-30T08:12:04", 3, "94"},
		{"2099-06-20T08:12:05", 3, "95"},
		{"2099-06-25T08:12:06", 4, "96"},
	}
	items := fixtureItems(groups)
	if len(items) != 7 {
		t.Fatalf("got %d physical rows, want 7", len(items))
	}
	for i, groupIndex := range []int{0, 0, 1, 2, 3, 4, 5} {
		if items[i].Group != groups[groupIndex] {
			t.Errorf("item %d has a different group key", i+1)
		}
	}
	if items[1].Start == nil || *items[1].Start != "2099-06-05T05:02:00" ||
		items[1].DetailID == nil || *items[1].DetailID != "2" {
		t.Fatal("existing second T1 row lost its identifying values")
	}
	if items[6].Start != nil || items[6].DetailID != nil {
		t.Fatal("physical T4 support row must preserve NULL VREPOC and ID2")
	}
}

func TestFixtureT3Times(t *testing.T) {
	for _, tc := range []struct{ period, penultimate, last string }{
		{"2099-06", "29", "30"},
		{"2099-07", "30", "31"},
	} {
		t.Run(tc.period, func(t *testing.T) {
			groups := []Group{
				{tc.period + "-05T08:12:01", 1, "91"},
				{tc.period + "-10T08:12:02", 2, "92"},
				{tc.period + "-15T08:12:03", 3, "93"},
				{tc.period + "-" + tc.last + "T08:12:04", 3, "94"},
				{tc.period + "-20T08:12:05", 3, "95"},
				{tc.period + "-25T08:12:06", 4, "96"},
			}
			items := fixtureItems(groups)
			for i, want := range []struct{ start, end, duration string }{
				{tc.period + "-14T05:04:00", tc.period + "-15T07:04:00", "1:02"},
				{tc.period + "-" + tc.penultimate + "T00:00:00", "", "2:00"},
				{tc.period + "-19T00:00:00", "", "2:00"},
			} {
				item := items[i+3]
				if item.Start == nil || *item.Start != want.start || item.duration == nil || *item.duration != want.duration {
					t.Errorf("incorrect start or duration for group %s", item.Group.ID1)
				}
				if want.end == "" {
					if item.end != nil {
						t.Errorf("group %s must be open", item.Group.ID1)
					}
				} else if item.end == nil || *item.end != want.end {
					t.Errorf("incorrect end for group %s", item.Group.ID1)
				}
			}
		})
	}
}

func TestFixtureReportDateMidnightAndLegacy(t *testing.T) {
	month, _ := time.Parse("2006-01", "2099-07")
	current := Config{Period: "2099-07", RunID: "20261225120000"}
	legacy := Config{Period: "2099-07", RunID: "20261221122515"}
	if got := fixtureReportDate(month, 5, 0, current).Format(dateTimeLayout); got != "2099-07-05T00:00:00" {
		t.Fatalf("new fixture date = %s", got)
	}
	if got := fixtureReportDate(month, 5, 0, legacy).Format(dateTimeLayout); got != "2099-07-05T08:12:01" {
		t.Fatalf("legacy fixture date = %s", got)
	}
}
