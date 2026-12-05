package main

import "fmt"

// newDIFields are the fields where a change may need a new DI (DIF002).
var newDIFields = []string{"issuing_agency", "brand_name", "version_model", "device_count", "labeler_duns",
	"sterile_packaged", "latex_required"}

const newDIMessage = "change may need a new DI; check the current GUDID guidance"

// byDI maps each primary DI to its first row and the 1-based row number.
func byDI(rows []Row) (map[string]Row, map[string]int) {
	out, num := map[string]Row{}, map[string]int{}
	for i, r := range rows {
		di := r["primary_di"]
		if _, seen := out[di]; di != "" && !seen {
			out[di], num[di] = r, i+1
		}
	}
	return out, num
}

// diffRows compares two exports by primary DI. It returns findings, added DIs, and removed DIs.
func diffRows(oldRows, newRows []Row) (findings []Finding, added, removed []string) {
	old, _ := byDI(oldRows)
	cur, num := byDI(newRows)
	for _, di := range sortedKeys(old) {
		r, ok := cur[di]
		if !ok {
			removed = append(removed, di)
			continue
		}
		o := old[di]
		fields := map[string]bool{}
		for k := range o {
			fields[k] = true
		}
		for k := range r {
			fields[k] = true
		}
		for _, field := range sortedKeys(fields) {
			a, b := o[field], r[field]
			if a == b {
				continue
			}
			change := repr(a) + " -> " + repr(b)
			if contains(newDIFields, field) {
				findings = append(findings, Finding{di, "DIF002", Warn, field, change + "; " + newDIMessage, num[di]})
			} else {
				findings = append(findings, Finding{di, "DIF001", Info, field, fmt.Sprint("changed ", change), num[di]})
			}
		}
	}
	for _, di := range sortedKeys(cur) {
		if _, ok := old[di]; !ok {
			added = append(added, di)
		}
	}
	return findings, added, removed
}
