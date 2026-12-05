package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Synthetic sample set. GS1 DIs use prefix 952, which GS1 reserves for demonstrations.
// Brand names start with DEMO; DUNS values are fake.

const (
	sampleHIBCC  = "A999DEMO10011"
	sampleICCBBA = "A9999DEMO0000001"
)

func sampleGS1(n int) string { return gs1(fmt.Sprintf("09520000000%02d", n)) }

func cleanRow(n int, di, agency, brand string) Row {
	return Row{
		"primary_di": di, "issuing_agency": agency, "publish_date": "2026-12-01",
		"distribution_status": inDist, "distribution_end_date": "",
		"brand_name": brand, "version_model": fmt.Sprintf("DM-%d00", n), "catalog_number": fmt.Sprintf("DM-%d00-C", n),
		"device_description": fmt.Sprintf("Synthetic demonstration device %03d", n),
		"labeler_duns":       fmt.Sprintf("%09d", n), "device_count": "1", "unit_of_use_di": "",
		"pi_lot": "Y", "pi_serial": "N", "pi_mfg_date": "N", "pi_exp_date": "Y", "pi_donation_id": "N",
		"kit": "N", "combination_product": "N", "hctp": "N", "single_use": "Y", "rx": "Y", "otc": "N",
		"mri_status": "MR Safe", "latex_required": "N", "sterile_packaged": "Y",
		"sterilize_before_use": "N", "sterilization_method": "", "product_code": "",
		"premarket_number": "", "premarket_exempt": "Y", "gmdn_code": "",
		"dm_subject": "N", "dm_di_different": "N", "dm_di": "",
		"contact_email": "labeling@example.com", "hibcc_label_form": "",
	}
}

// with returns a copy of r with the given field values.
func (r Row) with(kv ...string) Row {
	out := Row{}
	for k, v := range r {
		out[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}
	return out
}

// sampleDevices returns the 14 sample device rows. Rows 4-14 hold planted defects.
func sampleDevices() []Row {
	check, _ := hibccMod43("+" + sampleHIBCC)
	rows := []Row{
		cleanRow(1, sampleGS1(1), "GS1", "DEMO Probe"),
		cleanRow(2, sampleHIBCC, "HIBCC", "DEMO Tray").with("sterilize_before_use", "Y",
			"sterilization_method", "Moist Heat or Steam", "sterile_packaged", "N",
			"hibcc_label_form", "+"+sampleHIBCC+string(check)),
		cleanRow(3, sampleICCBBA, "ICCBBA", "DEMO Graft").with("hctp", "Y", "pi_donation_id", "Y", "pi_serial", "Y"),
		cleanRow(4, "09520000000036", "GS1", "DEMO Clamp"), // GUD002: check digit must be 5
	}
	planted := map[int][]string{
		5:  {"brand_name", "DEMO " + strings.Repeat("X", 76)},        // GUD003
		6:  {"distribution_status", notInDist},                       // GUD006
		7:  {"rx", "N", "otc", "N"},                                  // GUD007
		8:  {"sterilize_before_use", "Y"},                            // GUD008
		9:  {"device_count", "5", "pi_lot", "N", "pi_exp_date", "N"}, // GUD010, GUD014
		10: {"premarket_exempt", "N", "premarket_number", "K12345"},  // GUD012
		11: {"hctp", "Y", "pi_donation_id", "N"},                     // GUD013
		12: {"dm_subject", "Y", "dm_di_different", "Y"},              // GUD015
		13: nil,                                                      // GUD016: copy of row 1
		14: {"mri_status", "MRI ok"},                                 // GUD004
	}
	for n := 5; n <= 14; n++ {
		if n == 13 {
			rows = append(rows, rows[0].with("labeler_duns", "000000013"))
			continue
		}
		rows = append(rows, cleanRow(n, sampleGS1(n-1), "GS1", fmt.Sprintf("DEMO Device %03d", n)).with(planted[n]...))
	}
	return rows
}

// sampleDevicesV2 is a second export: a DIF002 change on row 1 and a DIF001 change on row 2.
func sampleDevicesV2() []Row {
	rows := sampleDevices()
	rows[0] = rows[0].with("brand_name", "DEMO Probe Plus")
	rows[1] = rows[1].with("catalog_number", "DM-200-C2")
	return rows
}

// samplePackages returns the 10 sample package rows.
func samplePackages() []Row {
	d := sampleDevices()
	pkg := func(di, agency, contents string, qty int, ptype string) Row {
		return Row{"package_di": di, "issuing_agency": agency, "contains_di": contents,
			"quantity": fmt.Sprint(qty), "package_type": ptype, "discontinue_date": ""}
	}
	box := gs1("1952000000001")
	loopA, loopB := gs1("1952000000005"), gs1("1952000000006")
	dup := gs1("1952000000007")
	return []Row{
		pkg(box, "GS1", d[0]["primary_di"], 10, "Box"),                    // clean tree, level 1
		pkg(gs1("2952000000001"), "GS1", box, 4, "Case"),                  // clean tree, level 2
		pkg(gs1("1952000000002"), "GS1", gs1("0952000000099"), 10, "Box"), // PKG002
		pkg(gs1("1952000000004"), "GS1", d[6]["primary_di"], 1, "Box"),    // PKG003
		pkg(loopA, "GS1", loopB, 2, "Box"),                                // PKG004
		pkg(loopB, "GS1", loopA, 2, "Case"),                               // PKG004
		pkg(dup, "GS1", d[7]["primary_di"], 5, "Box"),
		pkg(dup, "GS1", d[7]["primary_di"], 5, "Box"), // PKG005
		pkg("A999DEMO10013", "HIBCC", sampleHIBCC, 12, "Box"),
		pkg("A9999DEMO0000002", "ICCBBA", sampleICCBBA, 6, "Box"),
	}
}

// sampleFiles gives the sample CSV texts in write order.
func sampleFiles() [][2]string {
	cols := allDeviceColumns()
	return [][2]string{
		{"devices.csv", rowsToCSV(sampleDevices(), cols)},
		{"packages.csv", rowsToCSV(samplePackages(), PackageColumns)},
		{"devices_v2.csv", rowsToCSV(sampleDevicesV2(), cols)},
	}
}

// writeSamples writes the sample set to dir and returns the file paths.
func writeSamples(dir string) ([]string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	var paths []string
	for _, f := range sampleFiles() {
		// Join like the original: keep dir as given, add one separator if it has none at the end.
		path := dir + string(filepath.Separator) + f[0]
		if dir == "" || strings.HasSuffix(dir, "/") || strings.HasSuffix(dir, string(filepath.Separator)) {
			path = dir + f[0]
		}
		if err := os.WriteFile(path, []byte(f[1]), 0o644); err != nil {
			return paths, err
		}
		paths = append(paths, path)
	}
	return paths, nil
}
