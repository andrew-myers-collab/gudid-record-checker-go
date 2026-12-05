package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func sampleHeader(t *testing.T) string {
	data, err := os.ReadFile("samples/devices.csv")
	if err != nil {
		t.Fatal(err)
	}
	return strings.SplitN(lf(string(data)), "\n", 2)[0]
}

// TestInputErrors checks the documented exit code for each bad input or option.
func TestInputErrors(t *testing.T) {
	header := sampleHeader(t)
	cases := []struct {
		name    string
		args    []string
		code    int
		errText string
	}{
		{"missing file", []string{"check", filepath.Join(t.TempDir(), "missing.csv")}, 2, "cannot read"},
		{"empty file", []string{"check", writeTemp(t, "empty.csv", "")}, 2, "file is empty or has no header row"},
		{"unknown column", []string{"check", writeTemp(t, "bad.csv", header+",extra_column\n")}, 2, "unknown header column(s): extra_column"},
		{"missing column", []string{"check", writeTemp(t, "short.csv", "primary_di,issuing_agency\n")}, 2, "missing header column(s): publish_date"},
		{"packages header as devices", []string{"check", writeTemp(t, "pkghdr.csv", "package_di,issuing_agency,contains_di,quantity,package_type,discontinue_date\n")}, 2, "missing header column"},
		{"bad today", []string{"check", "samples/devices.csv", "--today", "2026-13-01"}, 2, "--today must be a real YYYY-MM-DD date"},
		{"bad format", []string{"--format", "xml", "demo"}, 2, "invalid choice: 'xml'"},
		{"unknown command", []string{"nosuchcommand"}, 2, "invalid choice"},
		{"no command", nil, 2, "required: command"},
		{"wrong option", []string{"diff", "a.csv", "b.csv", "--packages", "p.csv"}, 2, "unrecognized arguments"},
		{"too few args", []string{"packages", "samples/devices.csv"}, 2, "required: packages"},
		{"no value", []string{"check", "samples/devices.csv", "--today"}, 2, "expected one argument"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, out, errOut := runCLI(c.args...)
			if code != c.code {
				t.Fatalf("exit %d, want %d (stderr %q)", code, c.code, errOut)
			}
			if out != "" || !strings.Contains(errOut, c.errText) {
				t.Fatalf("stdout %q, stderr %q, want %q", out, errOut, c.errText)
			}
		})
	}
}

func TestLongRowIsError(t *testing.T) {
	p := writeTemp(t, "p.csv", strings.Join(PackageColumns, ",")+"\n1,2,3,4,5,6,7\n")
	code, _, errOut := runCLI("packages", "samples/devices.csv", p)
	if code != 2 || !strings.Contains(errOut, "data row 1 has more values than the header") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestCRLFInputGivesSameResult(t *testing.T) {
	data, err := os.ReadFile("samples/devices.csv")
	if err != nil {
		t.Fatal(err)
	}
	text := lf(string(data))
	crlf := writeTemp(t, "crlf.csv", "\xef\xbb\xbf"+strings.ReplaceAll(text, "\n", "\r\n"))
	lfPath := writeTemp(t, "lf.csv", text)
	_, a, _ := runCLI("check", crlf, "--today", "2026-12-01")
	_, b, _ := runCLI("check", lfPath, "--today", "2026-12-01")
	if a != b || a == "" {
		t.Fatalf("CRLF and LF output differ:\n%s\n%s", a, b)
	}
}

func TestShortRowFillsEmpty(t *testing.T) {
	rows, err := parseCSV("a,b,c\n x ,y\n", []string{"a", "b", "c"}, nil, "t")
	if err != nil || len(rows) != 1 || rows[0]["a"] != "x" || rows[0]["c"] != "" {
		t.Fatalf("got %v, %v", rows, err)
	}
}

func TestCSVOutputHeader(t *testing.T) {
	code, out, _ := runCLI("--format", "csv", "check", "samples/devices.csv", "--today", "2026-12-01")
	if code != 1 || strings.SplitN(out, "\n", 2)[0] != "di,id,severity,field,message" {
		t.Fatalf("exit %d, out %q", code, out)
	}
}

func TestOptionEqualsForm(t *testing.T) {
	_, a, _ := runCLI("check", "samples/devices.csv", "--format=json", "--today=2026-12-01")
	_, b, _ := runCLI("--format", "json", "--today", "2026-12-01", "check", "samples/devices.csv")
	if a != b || !strings.HasPrefix(a, "{\n") {
		t.Fatalf("outputs differ:\n%s\n%s", a, b)
	}
}

// TestDemo checks that the demo exits 1 by design (planted errors) and prints the summary lines.
func TestDemo(t *testing.T) {
	code, out, _ := runCLI("demo")
	if code != 1 {
		t.Fatalf("demo exit %d, want 1", code)
	}
	for _, line := range []string{
		"GUDID record check: 14 records, 14 ERROR, 2 WARN",
		"09520000000036: GUD002 ERROR primary_di: GS1 check digit is 6, expected 5",
		"    29520000000015  Case  x4  (40 units)",
		"GUDID record diff: 14 records, 0 ERROR, 1 WARN",
	} {
		if !strings.Contains(out, line) {
			t.Errorf("demo output has no line %q", line)
		}
	}
}

func TestSampleDataWritesFiles(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := runCLI("sample-data", "--out", dir)
	if code != 0 || strings.Count(out, "wrote ") != 3 {
		t.Fatalf("exit %d, out %q", code, out)
	}
	for _, name := range []string{"devices.csv", "packages.csv", "devices_v2.csv"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		want, _ := os.ReadFile("samples/" + name)
		if string(got) != lf(string(want)) {
			t.Errorf("%s differs from the committed sample", name)
		}
	}
}

func TestHelpExitsZero(t *testing.T) {
	code, out, _ := runCLI("--help")
	if code != 0 || !strings.HasPrefix(out, "usage: gudcheck") {
		t.Fatalf("exit %d, out %q", code, out)
	}
}
