package main

import (
	"fmt"
	"regexp"
	"time"
)

// Severity values.
const (
	Error = "ERROR"
	Warn  = "WARN"
	Info  = "INFO"
)

// Row is one CSV data row, keyed by header column. Values are trimmed.
type Row map[string]string

// Finding is one rule result. Row is the 1-based data row; it only breaks sort ties.
type Finding struct {
	DI, ID, Severity, Field, Message string
	Row                              int
}

// DeviceColumns are the required header columns of devices.csv, in file order.
var DeviceColumns = []string{
	"primary_di", "issuing_agency", "publish_date", "distribution_status", "distribution_end_date",
	"brand_name", "version_model", "catalog_number", "device_description", "labeler_duns",
	"device_count", "unit_of_use_di", "pi_lot", "pi_serial", "pi_mfg_date", "pi_exp_date",
	"pi_donation_id", "kit", "combination_product", "hctp", "single_use", "rx", "otc",
	"mri_status", "latex_required", "sterile_packaged", "sterilize_before_use",
	"sterilization_method", "product_code", "premarket_number", "premarket_exempt", "gmdn_code",
	"dm_subject", "dm_di_different", "dm_di", "contact_email",
}

// DeviceOptionalColumns may also be in the header.
var DeviceOptionalColumns = []string{"hibcc_label_form"}

var requiredFields = []string{
	"primary_di", "issuing_agency", "publish_date", "distribution_status", "brand_name",
	"version_model", "labeler_duns", "device_count", "device_description", "mri_status", "rx",
	"otc", "sterile_packaged", "sterilize_before_use", "kit", "combination_product", "single_use",
}

var booleanFields = []string{
	"pi_lot", "pi_serial", "pi_mfg_date", "pi_exp_date", "pi_donation_id", "kit",
	"combination_product", "hctp", "single_use", "rx", "otc", "latex_required",
	"sterile_packaged", "sterilize_before_use", "premarket_exempt", "dm_subject", "dm_di_different",
}

var dateFields = []string{"publish_date", "distribution_end_date"}

const (
	inDist    = "In Commercial Distribution"
	notInDist = "Not in Commercial Distribution"
)

// allowedLists keeps the order of the original rule table.
var allowedLists = []struct {
	field  string
	values []string
}{
	{"issuing_agency", Agencies},
	{"distribution_status", []string{inDist, notInDist}},
	{"mri_status", []string{"MR Safe", "MR Conditional", "MR Unsafe",
		"Labeling does not contain MRI Safety Information"}},
	// Subset of the GUDID sterilization method list.
	{"sterilization_method", []string{"Moist Heat or Steam", "Ethylene Oxide", "Radiation",
		"Dry Heat", "Hydrogen Peroxide", "Other"}},
}

var maxLength = []struct {
	field string
	limit int
}{{"brand_name", 80}, {"version_model", 40}, {"catalog_number", 40}, {"device_description", 2000}}

var piFields = []string{"pi_lot", "pi_serial", "pi_mfg_date", "pi_exp_date", "pi_donation_id"}

var (
	premarketRE   = regexp.MustCompile(`^(K|P|DEN|H|BK|BP|BN)\p{Nd}{6}$`)
	emailRE       = regexp.MustCompile(`^[^@\s\v\p{Z}\x{85}\x{1c}-\x{1f}]+@[^@\s\v\p{Z}\x{85}\x{1c}-\x{1f}]+\.[^@\s\v\p{Z}\x{85}\x{1c}-\x{1f}]+$`)
	dateRE        = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	productCodeRE = regexp.MustCompile(`^[A-Z]{3}$`)
)

// parseDate returns a date for a real YYYY-MM-DD value (year 1 or later).
func parseDate(s string) (time.Time, bool) {
	if !dateRE.MatchString(s) {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil || t.Year() < 1 {
		return time.Time{}, false
	}
	return t, true
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// checkRow returns the findings of one row. GUD016 needs the whole file; see checkDevices.
// A nil today skips GUD017.
func checkRow(row Row, today *time.Time) []Finding {
	v := func(k string) string { return row[k] }
	di := v("primary_di")
	var out []Finding
	add := func(rule, sev, field, msg string) {
		out = append(out, Finding{DI: di, ID: rule, Severity: sev, Field: field, Message: msg})
	}
	agency := v("issuing_agency")
	agencyOK := isAgency(agency)

	// GUD001: required fields.
	for _, f := range requiredFields {
		if v(f) == "" {
			add("GUD001", Error, f, "required field is empty")
		}
	}

	// GUD002: DI form for the agency, and the HIBCC label check character.
	if di != "" && agencyOK {
		if msg := checkDI(agency, di); msg != "" {
			add("GUD002", Error, "primary_di", msg)
		}
	}
	if agency == "HIBCC" && v("hibcc_label_form") != "" {
		if msg := checkHIBCCLabel(v("hibcc_label_form")); msg != "" {
			add("GUD002", Error, "hibcc_label_form", msg)
		}
	}

	// GUD003: length limits.
	for _, m := range maxLength {
		if n := runeLen(v(m.field)); n > m.limit {
			add("GUD003", Error, m.field, fmt.Sprintf("length %d is over the limit of %d", n, m.limit))
		}
	}

	// GUD004: booleans, dates, allowed values.
	for _, f := range booleanFields {
		if x := v(f); x != "" && x != "Y" && x != "N" {
			add("GUD004", Error, f, fmt.Sprintf("value %s is not Y or N", repr(x)))
		}
	}
	for _, f := range dateFields {
		if x := v(f); x != "" {
			if _, ok := parseDate(x); !ok {
				add("GUD004", Error, f, fmt.Sprintf("value %s is not a real YYYY-MM-DD date", repr(x)))
			}
		}
	}
	for _, a := range allowedLists {
		if x := v(a.field); x != "" && !contains(a.values, x) {
			add("GUD004", Error, a.field, fmt.Sprintf("value %s is not in the allowed list", repr(x)))
		}
	}

	// GUD005: number and code forms.
	if x := v("labeler_duns"); x != "" && !(runeLen(x) == 9 && isDecimal(x)) {
		add("GUD005", Error, "labeler_duns", "DUNS must be 9 digits")
	}
	if x := v("gmdn_code"); x != "" && !(runeLen(x) == 5 && isDecimal(x)) {
		add("GUD005", Error, "gmdn_code", "GMDN code must be 5 digits")
	}
	if x := v("product_code"); x != "" && !productCodeRE.MatchString(x) {
		add("GUD005", Error, "product_code", "FDA product code must be 3 letters A-Z")
	}

	// GUD006: distribution status and end date agree.
	status, end := v("distribution_status"), v("distribution_end_date")
	if status == notInDist && end == "" {
		add("GUD006", Error, "distribution_end_date", "end date is required when Not in Commercial Distribution")
	} else if status == inDist && end != "" {
		add("GUD006", Error, "distribution_end_date", "end date is set while In Commercial Distribution")
	}

	// GUD007: at least one of Rx and OTC.
	if v("rx") == "N" && v("otc") == "N" {
		add("GUD007", Error, "rx", "rx and otc are both N; at least one must be Y")
	}

	// GUD008: sterilization method agrees with sterilize_before_use.
	sbu, method := v("sterilize_before_use"), v("sterilization_method")
	if sbu == "Y" && method == "" {
		add("GUD008", Error, "sterilization_method", "method is required when sterilize_before_use = Y")
	} else if sbu == "N" && method != "" {
		add("GUD008", Error, "sterilization_method", "method is set while sterilize_before_use = N")
	}

	// GUD009 / GUD010: device count and unit of use DI.
	count := v("device_count")
	if count != "" && !intAtLeast(count, 1) {
		add("GUD009", Error, "device_count", fmt.Sprintf("value %s is not an integer >= 1", repr(count)))
	} else if count != "" && intAtLeast(count, 2) && v("unit_of_use_di") == "" {
		add("GUD010", Warn, "unit_of_use_di", fmt.Sprintf("device_count is %s but unit_of_use_di is empty", count))
	}

	// GUD011: unit of use DI form.
	if uou := v("unit_of_use_di"); uou != "" {
		if uou == di {
			add("GUD011", Error, "unit_of_use_di", "unit_of_use_di equals primary_di")
		} else if agencyOK {
			if msg := checkDI(agency, uou); msg != "" {
				add("GUD011", Error, "unit_of_use_di", msg)
			}
		}
	}

	// GUD012: premarket number.
	pm := v("premarket_number")
	if v("premarket_exempt") == "N" && pm == "" {
		add("GUD012", Error, "premarket_number", "required when premarket_exempt = N")
	} else if pm != "" && !premarketRE.MatchString(pm) {
		add("GUD012", Error, "premarket_number",
			fmt.Sprintf("value %s does not match K/P/DEN/H/BK/BP/BN + 6 digits", repr(pm)))
	}

	// GUD013: HCT/P and donation ID agree.
	hctp, don := v("hctp"), v("pi_donation_id")
	if hctp == "Y" && don == "N" {
		add("GUD013", Error, "pi_donation_id", "hctp = Y but pi_donation_id = N")
	} else if don == "Y" && hctp == "N" {
		add("GUD013", Error, "pi_donation_id", "pi_donation_id = Y but hctp = N")
	}

	// GUD014: no production identifier at all.
	allN := true
	for _, f := range piFields {
		allN = allN && v(f) == "N"
	}
	if allN {
		add("GUD014", Warn, "pi_lot", "no production identifier on the label; check this is intended")
	}

	// GUD015: direct marking DI.
	if v("dm_subject") == "Y" && v("dm_di_different") == "Y" && (v("dm_di") == "" || v("dm_di") == di) {
		add("GUD015", Error, "dm_di", "dm_di must be set and differ from primary_di when dm_di_different = Y")
	}

	// GUD017: publish date in the past.
	if pub, ok := parseDate(v("publish_date")); ok && today != nil && pub.Before(*today) {
		add("GUD017", Warn, "publish_date", fmt.Sprintf("publish_date %s is earlier than %s",
			v("publish_date"), today.Format("2006-01-02")))
	}

	// GUD018: contact email form.
	if x := v("contact_email"); x != "" && !emailRE.MatchString(x) {
		add("GUD018", Warn, "contact_email", "value does not look like an email address")
	}
	return out
}

// checkDevices returns the findings of all rows, with GUD016 for each repeated primary DI.
func checkDevices(rows []Row, today *time.Time) []Finding {
	var out []Finding
	firstRow := map[string]int{}
	for i, row := range rows {
		n := i + 1
		for _, f := range checkRow(row, today) {
			f.Row = n
			out = append(out, f)
		}
		di := row["primary_di"]
		if first, seen := firstRow[di]; di != "" && seen {
			out = append(out, Finding{di, "GUD016", Error, "primary_di",
				fmt.Sprintf("duplicate primary_di; first seen in data row %d", first), n})
		} else if !seen {
			firstRow[di] = n
		}
	}
	return out
}
