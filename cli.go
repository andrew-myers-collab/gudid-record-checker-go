package main

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// demoToday is a fixed date, so the demo output does not change from day to day.
const demoToday = "2026-12-01"

const usage = "usage: gudcheck [-h] [--format {text,json,csv}] [--today TODAY] {check,packages,diff,sample-data,demo} ..."

const help = usage + `

Offline checks for GUDID DI records in CSV form.

commands:
  check DEVICES [--packages PACKAGES]   all record rules, plus package rules when given
  packages DEVICES PACKAGES             package rules and a tree per primary DI
  diff OLD NEW                          field changes per primary DI
  sample-data [--out DIR]               write the synthetic sample set (default dir: samples)
  demo                                  run all commands on the built-in set (text only)

options (before or after the command):
  -h, --help                  show this help and exit
  --format {text,json,csv}    output form (default: text)
  --today YYYY-MM-DD          date for GUD017 (default: system date; demo: 2026-12-01)

exit codes: 0 = no ERROR, 1 = one or more ERROR, 2 = usage error, unreadable file, or bad header
`

// usageError is a command line problem (exit code 2).
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

// options holds the parsed command line.
type options struct {
	command  string
	format   string
	today    string
	todaySet bool
	packages string
	out      string
	args     []string
	help     bool
}

// positional counts and names per command.
var commandArgs = map[string][]string{
	"check":       {"devices"},
	"packages":    {"devices", "packages"},
	"diff":        {"old", "new"},
	"sample-data": {},
	"demo":        {},
}

// parseArgs reads global options before or after the command, and command options after it.
func parseArgs(argv []string) (options, error) {
	o := options{format: "text", out: "samples"}
	for i := 0; i < len(argv); i++ {
		arg := argv[i]
		if arg == "-h" || arg == "--help" {
			o.help = true
			return o, nil
		}
		if !strings.HasPrefix(arg, "-") || arg == "-" {
			if o.command == "" {
				if _, ok := commandArgs[arg]; !ok {
					return o, usageError{fmt.Sprintf("argument command: invalid choice: %s (choose from check, packages, diff, sample-data, demo)", repr(arg))}
				}
				o.command = arg
			} else {
				o.args = append(o.args, arg)
			}
			continue
		}
		name, value, hasValue := strings.Cut(arg, "=")
		known := name == "--format" || name == "--today" ||
			(name == "--packages" && o.command == "check") ||
			(name == "--out" && o.command == "sample-data")
		if !known {
			return o, usageError{"unrecognized arguments: " + arg}
		}
		if !hasValue {
			if i+1 >= len(argv) {
				return o, usageError{fmt.Sprintf("argument %s: expected one argument", name)}
			}
			i++
			value = argv[i]
		}
		switch name {
		case "--format":
			if value != "text" && value != "json" && value != "csv" {
				return o, usageError{fmt.Sprintf("argument --format: invalid choice: %s (choose from text, json, csv)", repr(value))}
			}
			o.format = value
		case "--today":
			o.today, o.todaySet = value, true
		case "--packages":
			o.packages = value
		case "--out":
			o.out = value
		}
	}
	if o.command == "" {
		return o, usageError{"the following arguments are required: command"}
	}
	want := commandArgs[o.command]
	if len(o.args) < len(want) {
		return o, usageError{"the following arguments are required: " + strings.Join(want[len(o.args):], ", ")}
	}
	if len(o.args) > len(want) {
		return o, usageError{"unrecognized arguments: " + strings.Join(o.args[len(want):], " ")}
	}
	return o, nil
}

// resolveToday gives the date for GUD017: --today, else the demo date, else the system date.
func resolveToday(o options) (time.Time, error) {
	text := o.today
	if !o.todaySet {
		if o.command != "demo" {
			now := time.Now()
			return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
		}
		text = demoToday
	}
	d, ok := parseDate(text)
	if !ok {
		return d, usageError{"--today must be a real YYYY-MM-DD date"}
	}
	return d, nil
}

func exitCode(fs []Finding) int {
	if countSeverity(fs, Error) > 0 {
		return 1
	}
	return 0
}

func runCheck(devices, packages []Row, format string, today time.Time) (string, int) {
	fs := checkDevices(devices, &today)
	if packages != nil {
		fs = append(fs, checkPackages(devices, packages)...)
	}
	return Report{Title: "GUDID record check", Records: len(devices), Findings: fs}.Format(format), exitCode(fs)
}

func runPackages(devices, packages []Row, format string) (string, int) {
	fs := checkPackages(devices, packages)
	r := Report{Title: "GUDID package check", Records: len(packages), Findings: fs, Lines: allTrees(devices, packages)}
	return r.Format(format), exitCode(fs)
}

func runDiff(old, cur []Row, format string) (string, int) {
	fs, added, removed := diffRows(old, cur)
	var lines []string
	for _, di := range added {
		lines = append(lines, "Added DI: "+di)
	}
	for _, di := range removed {
		lines = append(lines, "Removed DI: "+di)
	}
	r := Report{Title: "GUDID record diff", Records: len(cur), Findings: fs, Lines: lines,
		Lists: map[string][]string{"added": added, "removed": removed}, ListKeys: []string{"added", "removed"}}
	return r.Format(format), exitCode(fs)
}

// runDemo runs check, one package tree, and diff on the built-in sample set (text only).
func runDemo(today time.Time) (string, int, error) {
	files := sampleFiles()
	dev, err := parseCSV(files[0][1], DeviceColumns, DeviceOptionalColumns, "devices")
	if err != nil {
		return "", 2, err
	}
	pkg, err := parseCSV(files[1][1], PackageColumns, nil, "packages")
	if err != nil {
		return "", 2, err
	}
	v2, err := parseCSV(files[2][1], DeviceColumns, DeviceOptionalColumns, "v2")
	if err != nil {
		return "", 2, err
	}
	out, code := runCheck(dev, pkg, "text", today)
	tree := strings.Join(treeLines(dev[0]["primary_di"], pkg), "\n") + "\n"
	diffOut, _ := runDiff(dev, v2, "text")
	return strings.Join([]string{out, tree, diffOut}, "\n"), code, nil
}

// run is the whole program. It returns the exit code.
func run(argv []string, stdout, stderr io.Writer) int {
	o, err := parseArgs(argv)
	if err == nil && o.help {
		fmt.Fprint(stdout, help)
		return 0
	}
	var today time.Time
	if err == nil {
		today, err = resolveToday(o)
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s\ngudcheck: error: %s\n", usage, err)
		return 2
	}

	out, code, err := dispatch(o, today)
	var inErr *InputError
	if errors.As(err, &inErr) {
		fmt.Fprintf(stderr, "error: %s\n", inErr)
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %s\n", err)
		return 1
	}
	fmt.Fprint(stdout, out)
	return code
}

func dispatch(o options, today time.Time) (string, int, error) {
	switch o.command {
	case "check":
		var pkg []Row
		if o.packages != "" { // the original reads the packages file first
			p, err := loadPackages(o.packages)
			if err != nil {
				return "", 2, err
			}
			pkg = p
		}
		dev, err := loadDevices(o.args[0])
		if err != nil {
			return "", 2, err
		}
		out, code := runCheck(dev, pkg, o.format, today)
		return out, code, nil
	case "packages", "diff":
		a, err := loadDevices(o.args[0])
		if err != nil {
			return "", 2, err
		}
		var b []Row
		if o.command == "packages" {
			b, err = loadPackages(o.args[1])
		} else {
			b, err = loadDevices(o.args[1])
		}
		if err != nil {
			return "", 2, err
		}
		if o.command == "packages" {
			out, code := runPackages(a, b, o.format)
			return out, code, nil
		}
		out, code := runDiff(a, b, o.format)
		return out, code, nil
	case "sample-data":
		paths, err := writeSamples(o.out)
		if err != nil {
			return "", 1, err
		}
		var b strings.Builder
		for _, p := range paths {
			fmt.Fprintf(&b, "wrote %s\n", p)
		}
		return b.String(), 0, nil
	default:
		return runDemo(today)
	}
}
