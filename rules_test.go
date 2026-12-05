package main

import (
	"sort"
	"strings"
	"testing"
	"time"
)

var testToday = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

func clean() Row { return cleanRow(1, "09520000000011", "GS1", "DEMO Probe") }

func ruleIDs(rows ...Row) []string {
	set := map[string]bool{}
	for _, f := range checkDevices(rows, &testToday) {
		set[f.ID] = true
	}
	return sortedKeys(set)
}

func TestCleanRowIsSilent(t *testing.T) {
	if got := ruleIDs(clean()); len(got) != 0 {
		t.Fatalf("clean row gave %v", got)
	}
}

// TestRulesFire changes the clean row and expects the rule to fire.
func TestRulesFire(t *testing.T) {
	cases := []struct {
		rule   string
		change []string
	}{
		{"GUD001", []string{"brand_name", ""}},
		{"GUD002", []string{"primary_di", "09520000000012"}},
		{"GUD003", []string{"version_model", strings.Repeat("V", 41)}},
		{"GUD004", []string{"rx", "yes"}},
		{"GUD004", []string{"publish_date", "2026-02-30"}},
		{"GUD004", []string{"sterilization_method", "Boiled", "sterilize_before_use", "Y"}},
		{"GUD005", []string{"labeler_duns", "12345"}},
		{"GUD005", []string{"gmdn_code", "1234"}},
		{"GUD005", []string{"product_code", "AB1"}},
		{"GUD006", []string{"distribution_status", notInDist}},
		{"GUD006", []string{"distribution_end_date", "2027-01-01"}},
		{"GUD007", []string{"rx", "N", "otc", "N"}},
		{"GUD008", []string{"sterilize_before_use", "Y"}},
		{"GUD008", []string{"sterilization_method", "Radiation"}},
		{"GUD009", []string{"device_count", "0"}},
		{"GUD009", []string{"device_count", "two"}},
		{"GUD010", []string{"device_count", "10"}},
		{"GUD011", []string{"unit_of_use_di", "09520000000011"}},
		{"GUD011", []string{"unit_of_use_di", "09520000000012"}},
		{"GUD012", []string{"premarket_exempt", "N"}},
		{"GUD012", []string{"premarket_number", "K1234567"}},
		{"GUD013", []string{"hctp", "Y"}},
		{"GUD013", []string{"pi_donation_id", "Y"}},
		{"GUD014", []string{"pi_lot", "N", "pi_exp_date", "N"}},
		{"GUD015", []string{"dm_subject", "Y", "dm_di_different", "Y"}},
		{"GUD017", []string{"publish_date", "2026-11-30"}},
		{"GUD018", []string{"contact_email", "not an email"}},
	}
	for _, c := range cases {
		t.Run(c.rule+"_"+c.change[0], func(t *testing.T) {
			got := ruleIDs(clean().with(c.change...))
			if !contains(got, c.rule) {
				t.Fatalf("%s did not fire for %v; got %v", c.rule, c.change, got)
			}
		})
	}
}

// TestRulesSilent checks values that must not fire a rule.
func TestRulesSilent(t *testing.T) {
	cases := []struct {
		rule   string
		change []string
	}{
		{"GUD003", []string{"version_model", strings.Repeat("V", 40)}},
		{"GUD006", []string{"distribution_status", notInDist, "distribution_end_date", "2026-12-31"}},
		{"GUD010", []string{"device_count", "10", "unit_of_use_di", "09520000000028"}},
		{"GUD012", []string{"premarket_exempt", "N", "premarket_number", "DEN123456"}},
		{"GUD015", []string{"dm_subject", "Y", "dm_di_different", "Y", "dm_di", "09520000000028"}},
		{"GUD017", []string{"publish_date", "2026-12-01"}},
		{"GUD018", []string{"contact_email", "a.b@example.org"}},
	}
	for _, c := range cases {
		t.Run(c.rule+"_"+c.change[0], func(t *testing.T) {
			if got := ruleIDs(clean().with(c.change...)); contains(got, c.rule) {
				t.Fatalf("%s fired for %v", c.rule, c.change)
			}
		})
	}
}

func TestGUD002HIBCCLabel(t *testing.T) {
	row := cleanRow(2, "A999DEMO10011", "HIBCC", "DEMO Tray").with("hibcc_label_form", "+A999DEMO10011Z")
	if got := ruleIDs(row); strings.Join(got, ",") != "GUD002" {
		t.Fatalf("got %v", got)
	}
}

func TestGUD016Duplicate(t *testing.T) {
	fs := checkDevices([]Row{clean(), clean()}, &testToday)
	if len(fs) != 1 || fs[0].ID != "GUD016" || fs[0].Row != 2 ||
		fs[0].Message != "duplicate primary_di; first seen in data row 1" {
		t.Fatalf("got %+v", fs)
	}
}

func TestGUD017SkippedWithoutToday(t *testing.T) {
	if fs := checkDevices([]Row{clean().with("publish_date", "2000-01-01")}, nil); len(fs) != 0 {
		t.Fatalf("got %+v", fs)
	}
}

// TestSampleRowsGiveExactIDs is the expected rule table per sample row of the original.
func TestSampleRowsGiveExactIDs(t *testing.T) {
	want := map[int]string{4: "GUD002", 5: "GUD003", 6: "GUD006", 7: "GUD007", 8: "GUD008",
		9: "GUD010,GUD014", 10: "GUD012", 11: "GUD013", 12: "GUD015", 13: "GUD016", 14: "GUD004"}
	got := map[int][]string{}
	for _, f := range checkDevices(sampleDevices(), &testToday) {
		got[f.Row] = append(got[f.Row], f.ID)
	}
	for n := 1; n <= 14; n++ {
		ids := got[n]
		sort.Strings(ids)
		if strings.Join(ids, ",") != want[n] {
			t.Errorf("row %d: got %v, want %s", n, ids, want[n])
		}
	}
}
