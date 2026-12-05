package main

import (
	"fmt"
	"reflect"
	"testing"
)

const (
	tDev  = "09520000000011"
	tBox  = "19520000000018"
	tCase = "29520000000015"
)

func tPkg(di, contents string, qty int, agency, disc string) Row {
	return Row{"package_di": di, "issuing_agency": agency, "contains_di": contents,
		"quantity": fmt.Sprint(qty), "package_type": "Box", "discontinue_date": disc}
}

func pkgFound(pkgs ...Row) []string {
	var out []string
	for _, f := range checkPackages([]Row{clean()}, pkgs) {
		out = append(out, f.ID+" "+f.DI)
	}
	return out
}

func TestPackageRules(t *testing.T) {
	cases := []struct {
		name string
		pkgs []Row
		want []string
	}{
		{"clean tree", []Row{tPkg(tBox, tDev, 10, "GS1", ""), tPkg(tCase, tBox, 4, "GS1", "")}, nil},
		{"PKG001 check digit", []Row{tPkg("19520000000019", tDev, 10, "GS1", "")}, []string{"PKG001 19520000000019"}},
		{"PKG001 primary", []Row{tPkg(tDev, tDev, 10, "GS1", "")}, []string{"PKG001 " + tDev, "PKG004 " + tDev}},
		{"PKG002", []Row{tPkg(tBox, "09520000000998", 10, "GS1", "")}, []string{"PKG002 " + tBox}},
		{"PKG003", []Row{tPkg(tBox, tDev, 1, "GS1", "")}, []string{"PKG003 " + tBox}},
		{"PKG005", []Row{tPkg(tBox, tDev, 10, "GS1", ""), tPkg(tBox, tDev, 10, "GS1", "")}, []string{"PKG005 " + tBox}},
		{"PKG006", []Row{tPkg("A999DEMO10013", tDev, 10, "HIBCC", "")}, []string{"PKG006 A999DEMO10013"}},
		{"PKG007", []Row{tPkg(tBox, tDev, 10, "GS1", "2026-06-30")}, []string{"PKG007 " + tBox}},
		{"PKG007 silent", []Row{tPkg(tBox, tDev, 10, "GS1", "2026-06-30"), tPkg("19520000000025", tDev, 10, "GS1", "")}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := pkgFound(c.pkgs...); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestPKG004LoopNamed(t *testing.T) {
	fs := checkPackages([]Row{clean()}, []Row{tPkg(tBox, tCase, 2, "GS1", ""), tPkg(tCase, tBox, 2, "GS1", "")})
	if len(fs) != 1 || fs[0].ID != "PKG004" {
		t.Fatalf("got %+v", fs)
	}
	if want := fmt.Sprintf("loop: %s -> %s -> %s", tBox, tCase, tBox); fs[0].Message != want {
		t.Fatalf("got %q, want %q", fs[0].Message, want)
	}
}

func TestTreeTotals(t *testing.T) {
	c := tPkg(tCase, tBox, 4, "GS1", "")
	c["package_type"] = "Case"
	got := treeLines(tDev, []Row{c, tPkg(tBox, tDev, 10, "GS1", "")})
	want := []string{
		"Package tree " + tDev,
		"  " + tBox + "  Box  x10  (10 units)",
		"    " + tCase + "  Case  x4  (40 units)",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
}

func TestDiff(t *testing.T) {
	old := []Row{clean()}
	cases := []struct {
		name, field, value, id, sev string
	}{
		{"DIF001", "catalog_number", "DM-100-X", "DIF001", Info},
		{"DIF002", "brand_name", "DEMO Probe Plus", "DIF002", Warn},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs, _, _ := diffRows(old, []Row{clean().with(c.field, c.value)})
			if len(fs) != 1 || fs[0].ID != c.id || fs[0].Severity != c.sev || fs[0].Field != c.field {
				t.Fatalf("got %+v", fs)
			}
		})
	}
	fs, added, removed := diffRows(
		[]Row{clean(), clean().with("primary_di", "09520000000028")},
		[]Row{clean(), clean().with("primary_di", "09520000000035")})
	if len(fs) != 0 || !reflect.DeepEqual(added, []string{"09520000000035"}) ||
		!reflect.DeepEqual(removed, []string{"09520000000028"}) {
		t.Fatalf("got %v %v %v", fs, added, removed)
	}
}
