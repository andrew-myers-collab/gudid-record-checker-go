package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"
)

// InputError is a usage or input problem. It ends the run with exit code 2.
type InputError struct{ msg string }

func (e *InputError) Error() string { return e.msg }

func inputErr(format string, a ...any) error { return &InputError{fmt.Sprintf(format, a...)} }

// parseCSV checks the header and returns the data rows with trimmed values.
// Short rows get "" for the missing columns; long rows are an error.
func parseCSV(text string, required, optional []string, name string) ([]Row, error) {
	// The first line is the header, even when it is blank.
	if first, _, _ := strings.Cut(text, "\n"); strings.TrimRight(first, "\r") == "" {
		return nil, inputErr("%s: file is empty or has no header row", name)
	}
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	records, err := r.ReadAll()
	if err != nil {
		return nil, inputErr("%s: cannot parse CSV: %v", name, err)
	}
	if len(records) == 0 {
		return nil, inputErr("%s: file is empty or has no header row", name)
	}
	header := make([]string, len(records[0]))
	for i, h := range records[0] {
		header[i] = strip(h)
	}
	var missing, unknown []string
	for _, c := range required {
		if !contains(header, c) {
			missing = append(missing, c)
		}
	}
	for _, c := range header {
		if !contains(required, c) && !contains(optional, c) {
			unknown = append(unknown, c)
		}
	}
	if len(missing) > 0 {
		return nil, inputErr("%s: missing header column(s): %s", name, strings.Join(missing, ", "))
	}
	if len(unknown) > 0 {
		return nil, inputErr("%s: unknown header column(s): %s", name, strings.Join(unknown, ", "))
	}
	rows := make([]Row, 0, len(records)-1)
	for i, rec := range records[1:] {
		if len(rec) > len(header) {
			return nil, inputErr("%s: data row %d has more values than the header", name, i+1)
		}
		row := Row{}
		for j, col := range header {
			row[col] = ""
			if j < len(rec) {
				row[col] = strip(rec[j])
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// readText reads a UTF-8 file and drops a leading byte order mark.
func readText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) {
			err = pe.Err
		}
		return "", inputErr("cannot read %s: %v", path, err)
	}
	if !utf8.Valid(data) {
		return "", inputErr("cannot read %s: file is not valid UTF-8", path)
	}
	return strings.TrimPrefix(string(data), "\xef\xbb\xbf"), nil
}

func allDeviceColumns() []string {
	return append(append([]string(nil), DeviceColumns...), DeviceOptionalColumns...)
}

func loadDevices(path string) ([]Row, error) {
	text, err := readText(path)
	if err != nil {
		return nil, err
	}
	return parseCSV(text, DeviceColumns, DeviceOptionalColumns, path)
}

func loadPackages(path string) ([]Row, error) {
	text, err := readText(path)
	if err != nil {
		return nil, err
	}
	return parseCSV(text, PackageColumns, nil, path)
}

// writeCSV writes a header and rows with LF line ends. A field is quoted only when it
// holds a comma, a quote, or a line end.
func writeCSV(w io.Writer, columns []string, rows [][]string) {
	line := func(fields []string) {
		out := make([]string, len(fields))
		for i, f := range fields {
			if strings.ContainsAny(f, ",\"\r\n") {
				f = `"` + strings.ReplaceAll(f, `"`, `""`) + `"`
			}
			out[i] = f
		}
		fmt.Fprintln(w, strings.Join(out, ","))
	}
	line(columns)
	for _, r := range rows {
		line(r)
	}
}

// rowsToCSV gives CSV text for map rows in column order.
func rowsToCSV(rows []Row, columns []string) string {
	var b strings.Builder
	table := make([][]string, len(rows))
	for i, r := range rows {
		table[i] = make([]string, len(columns))
		for j, c := range columns {
			table[i][j] = r[c]
		}
	}
	writeCSV(&b, columns, table)
	return b.String()
}
