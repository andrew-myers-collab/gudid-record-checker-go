package main

import (
	"fmt"
	"sort"
	"strings"
)

// OutputColumns are the CSV report columns and the keys of each JSON finding, in order.
var OutputColumns = []string{"di", "id", "severity", "field", "message"}

// sortFindings orders findings by DI, rule ID, field, then data row.
func sortFindings(fs []Finding) []Finding {
	out := append([]Finding(nil), fs...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.DI != b.DI {
			return a.DI < b.DI
		}
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Field != b.Field {
			return a.Field < b.Field
		}
		return a.Row < b.Row
	})
	return out
}

func (f Finding) values() []string { return []string{f.DI, f.ID, f.Severity, f.Field, f.Message} }

func countSeverity(fs []Finding, sev string) int {
	n := 0
	for _, f := range fs {
		if f.Severity == sev {
			n++
		}
	}
	return n
}

// Report is one command result before it is put in text, JSON, or CSV form.
type Report struct {
	Title    string
	Records  int
	Findings []Finding
	Lines    []string            // extra text lines (trees, added and removed DIs)
	Lists    map[string][]string // extra JSON lists (diff: added, removed)
	ListKeys []string            // order of the extra JSON lists
}

// Format returns the report as text, json, or csv.
func (r Report) Format(format string) string {
	fs := sortFindings(r.Findings)
	var b strings.Builder
	switch format {
	case "json":
		b.WriteString("{\n")
		fmt.Fprintf(&b, "  \"records\": %d,\n", r.Records)
		if len(fs) == 0 {
			b.WriteString("  \"findings\": [],\n")
		} else {
			b.WriteString("  \"findings\": [\n")
			for i, f := range fs {
				b.WriteString("    {\n")
				for k, v := range f.values() {
					sep := ","
					if k == len(OutputColumns)-1 {
						sep = ""
					}
					fmt.Fprintf(&b, "      %s: %s%s\n", jsonString(OutputColumns[k]), jsonString(v), sep)
				}
				b.WriteString("    }")
				if i < len(fs)-1 {
					b.WriteString(",")
				}
				b.WriteString("\n")
			}
			b.WriteString("  ],\n")
		}
		b.WriteString("  \"summary\": {\n")
		fmt.Fprintf(&b, "    \"ERROR\": %d,\n    \"WARN\": %d\n  }", countSeverity(fs, Error), countSeverity(fs, Warn))
		for _, key := range r.ListKeys {
			list := r.Lists[key]
			fmt.Fprintf(&b, ",\n  %s: ", jsonString(key))
			if len(list) == 0 {
				b.WriteString("[]")
				continue
			}
			b.WriteString("[\n")
			for i, s := range list {
				b.WriteString("    " + jsonString(s))
				if i < len(list)-1 {
					b.WriteString(",")
				}
				b.WriteString("\n")
			}
			b.WriteString("  ]")
		}
		b.WriteString("\n}\n")
	case "csv":
		rows := make([][]string, len(fs))
		for i, f := range fs {
			rows[i] = f.values()
		}
		writeCSV(&b, OutputColumns, rows)
	default:
		fmt.Fprintf(&b, "%s: %d records, %d ERROR, %d WARN\n", r.Title, r.Records,
			countSeverity(fs, Error), countSeverity(fs, Warn))
		for _, f := range fs {
			di := f.DI
			if di == "" {
				di = "(no DI)"
			}
			fmt.Fprintf(&b, "%s: %s %s %s: %s\n", di, f.ID, f.Severity, f.Field, f.Message)
		}
		for _, l := range r.Lines {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}

// jsonString quotes a string with ASCII-only escapes, the same bytes as Python json.dumps.
func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			switch {
			case r < 0x20 || (r > 0x7f && r < 0x10000):
				fmt.Fprintf(&b, `\u%04x`, r)
			case r >= 0x10000:
				r1, r2 := utf16Pair(r)
				fmt.Fprintf(&b, `\u%04x\u%04x`, r1, r2)
			default:
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func utf16Pair(r rune) (rune, rune) {
	r -= 0x10000
	return 0xd800 + (r>>10)&0x3ff, 0xdc00 + r&0x3ff
}
