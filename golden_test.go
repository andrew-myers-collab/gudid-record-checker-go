package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type goldenCase struct {
	Name     string   `json:"name"`
	Args     []string `json:"args"`
	Exit     int      `json:"exit"`
	Expected string   `json:"expected"`
}

// lf reads text and normalizes CRLF, so LF and CRLF checkouts both pass.
func lf(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

func runCLI(args ...string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// TestGolden runs each case that the original program made and compares the output.
func TestGolden(t *testing.T) {
	data, err := os.ReadFile("golden/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Cases []goldenCase }
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Cases) < 3 {
		t.Fatalf("want 3 or more golden cases, got %d", len(doc.Cases))
	}
	for _, c := range doc.Cases {
		t.Run(c.Name, func(t *testing.T) {
			want, err := os.ReadFile(c.Expected)
			if err != nil {
				t.Fatal(err)
			}
			code, got, stderr := runCLI(c.Args...)
			if code != c.Exit {
				t.Errorf("exit code %d, want %d (stderr: %s)", code, c.Exit, stderr)
			}
			if lf(got) != lf(string(want)) {
				t.Errorf("output differs from %s\n--- got ---\n%s\n--- want ---\n%s", c.Expected, got, want)
			}
		})
	}
}

// TestGoldenJSONParses checks that each JSON golden output is valid JSON with the report keys.
func TestGoldenJSONParses(t *testing.T) {
	for _, name := range []string{"clean_check_json", "defects_check_json", "edge_check_json", "diff_json"} {
		code, out, _ := runCLI(argsOf(t, name)...)
		_ = code
		var doc map[string]any
		if err := json.Unmarshal([]byte(out), &doc); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, k := range []string{"records", "findings", "summary"} {
			if _, ok := doc[k]; !ok {
				t.Errorf("%s: key %q missing", name, k)
			}
		}
	}
}

func argsOf(t *testing.T, name string) []string {
	t.Helper()
	data, err := os.ReadFile("golden/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct{ Cases []goldenCase }
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	for _, c := range doc.Cases {
		if c.Name == name {
			return c.Args
		}
	}
	t.Fatalf("no golden case %s", name)
	return nil
}

// TestSampleFilesMatchGenerator compares the committed samples with the built-in generator.
func TestSampleFilesMatchGenerator(t *testing.T) {
	for _, f := range sampleFiles() {
		data, err := os.ReadFile("samples/" + f[0])
		if err != nil {
			t.Fatal(err)
		}
		if lf(string(data)) != f[1] {
			t.Errorf("samples/%s differs from the generator", f[0])
		}
	}
}
