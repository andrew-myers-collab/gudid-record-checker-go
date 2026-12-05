# gudid-record-checker-go

[![ci](https://github.com/andrew-myers-collab/gudid-record-checker-go/actions/workflows/ci.yml/badge.svg)](https://github.com/andrew-myers-collab/gudid-record-checker-go/actions/workflows/ci.yml)

A Go port of `gudid-record-checker` (Python). Same rules, same rule IDs, same messages, same exit codes,
and the same reports on the same synthetic data, so a reader can compare the two implementations.

## Problem

Device identifier (UDI-DI) records for the public FDA GUDID database often fail at submission, or go in with
quiet errors: a wrong check digit, a package that contains itself, a missing sterilization method, or a sterile
flag that disagrees with the label. `gudcheck` reads DI records from CSV before submission and checks them
against a fixed, documented subset of the public GUDID data element rules. It runs offline. It has no
submission, upload, or lookup function.

All data is synthetic. GS1 DIs use prefix 952 (reserved by GS1 for demonstrations), brand names start with
`DEMO`, and DUNS values are `000000001` to `000000014`.

## Quick start

Go 1.22 or later, standard library only. No install step.

```
go run . demo
go run . sample-data --out samples
go run . check samples/devices.csv --packages samples/packages.csv --today 2026-12-01
go run . packages samples/devices.csv samples/packages.csv
go run . diff samples/devices.csv samples/devices_v2.csv
go test ./...
```

Global options: `--format text|json|csv` (default `text`) and `--today YYYY-MM-DD` (default: system date;
the demo uses 2026-12-01 so its output is stable). Both can go before or after the command.

Exit codes: `0` = no ERROR, `1` = one or more ERROR, `2` = usage error, unreadable file, or bad header.
The demo set has planted errors, so `demo` exits `1` by design; CI asserts that exit code.

## Sample output

Output of `go run . demo` (the same command runs in the CI Demo step):

```
GUDID record check: 14 records, 14 ERROR, 2 WARN
09520000000011: GUD016 ERROR primary_di: duplicate primary_di; first seen in data row 1
09520000000036: GUD002 ERROR primary_di: GS1 check digit is 6, expected 5
09520000000042: GUD003 ERROR brand_name: length 81 is over the limit of 80
09520000000059: GUD006 ERROR distribution_end_date: end date is required when Not in Commercial Distribution
09520000000066: GUD007 ERROR rx: rx and otc are both N; at least one must be Y
09520000000073: GUD008 ERROR sterilization_method: method is required when sterilize_before_use = Y
09520000000080: GUD010 WARN unit_of_use_di: device_count is 5 but unit_of_use_di is empty
09520000000080: GUD014 WARN pi_lot: no production identifier on the label; check this is intended
09520000000097: GUD012 ERROR premarket_number: value 'K12345' does not match K/P/DEN/H/BK/BP/BN + 6 digits
09520000000103: GUD013 ERROR pi_donation_id: hctp = Y but pi_donation_id = N
09520000000110: GUD015 ERROR dm_di: dm_di must be set and differ from primary_di when dm_di_different = Y
09520000000134: GUD004 ERROR mri_status: value 'MRI ok' is not in the allowed list
19520000000025: PKG002 ERROR contains_di: contains_di '09520000000998' is neither a primary DI nor a package DI
19520000000049: PKG003 ERROR quantity: quantity '1' is not an integer >= 2
19520000000056: PKG004 ERROR contains_di: loop: 19520000000056 -> 19520000000063 -> 19520000000056
19520000000070: PKG005 ERROR package_di: duplicate package_di; first seen in data row 7

Package tree 09520000000011
  19520000000018  Box  x10  (10 units)
    29520000000015  Case  x4  (40 units)

GUDID record diff: 14 records, 0 ERROR, 1 WARN
09520000000011: DIF002 WARN brand_name: 'DEMO Probe' -> 'DEMO Probe Plus'; change may need a new DI; check the current GUDID guidance
A999DEMO10011: DIF001 INFO catalog_number: changed 'DM-200-C' -> 'DM-200-C2'
```

JSON shape: `{"records":N,"findings":[{"di","id","severity","field","message"}],"summary":{"ERROR":n,"WARN":n}}`.
The `diff` JSON also has `added` and `removed` lists. CSV output has the header `di,id,severity,field,message`.

## CSV columns

`devices.csv`: UTF-8, header row, one row per primary DI. Booleans are `Y`/`N`; dates are `YYYY-MM-DD`.
A missing column or an unknown column ends the run with exit 2. LF and CRLF line ends both work.

| Column | Allowed values / form |
|---|---|
| primary_di | DI form for its agency (see below); required |
| issuing_agency | `GS1`, `HIBCC`, `ICCBBA`; required |
| publish_date | real `YYYY-MM-DD`; required |
| distribution_status | `In Commercial Distribution`, `Not in Commercial Distribution`; required |
| distribution_end_date | real `YYYY-MM-DD`; set only when Not in Commercial Distribution |
| brand_name, version_model, catalog_number, device_description | text; max 80, 40, 40, 2000 characters |
| labeler_duns | 9 digits; required |
| device_count | integer >= 1; required |
| unit_of_use_di | DI form for the row agency; not equal to primary_di |
| pi_lot, pi_serial, pi_mfg_date, pi_exp_date, pi_donation_id | `Y`/`N` |
| kit, combination_product, single_use, rx, otc, sterile_packaged, sterilize_before_use | `Y`/`N`; required |
| hctp, latex_required, premarket_exempt, dm_subject, dm_di_different | `Y`/`N` |
| mri_status | `MR Safe`, `MR Conditional`, `MR Unsafe`, `Labeling does not contain MRI Safety Information`; required |
| sterilization_method | `Moist Heat or Steam`, `Ethylene Oxide`, `Radiation`, `Dry Heat`, `Hydrogen Peroxide`, `Other` (subset) |
| product_code | 3 letters A-Z |
| premarket_number | `^(K\|P\|DEN\|H\|BK\|BP\|BN)\d{6}$` (simplified form) |
| gmdn_code | 5 digits (form only) |
| dm_di | DI; differs from primary_di |
| contact_email | `^[^@\s]+@[^@\s]+\.[^@\s]+$` |
| hibcc_label_form | optional column; HIBCC label form `+...C` for the modulo 43 check |

`packages.csv`: `package_di, issuing_agency, contains_di, quantity, package_type, discontinue_date`.

## Rules

Source: FDA GUDID guidance (December 17, 2024), Appendix B, GUDID Data Elements Reference Table.

| ID | Sev | Fires when |
|---|---|---|
| GUD001 | ERROR | A required column is empty |
| GUD002 | ERROR | DI form fails its agency rule (GS1 message gives the expected check digit); HIBCC label form fails modulo 43 |
| GUD003 | ERROR | Length over 80 / 40 / 40 / 2000 |
| GUD004 | ERROR | Boolean not `Y`/`N`, date not a real `YYYY-MM-DD`, value not in an allowed list |
| GUD005 | ERROR | DUNS not 9 digits; GMDN code not 5 digits; product code not 3 letters |
| GUD006 | ERROR | Not in distribution with no end date, or end date set while in distribution |
| GUD007 | ERROR | Rx and OTC both `N` |
| GUD008 | ERROR | Sterilization method missing when sterilize before use = `Y`, or set when `N` |
| GUD009 | ERROR | Device count not an integer >= 1 |
| GUD010 | WARN | Device count > 1 and no unit of use DI |
| GUD011 | ERROR | Unit of use DI equals the primary DI, or fails the DI form |
| GUD012 | ERROR | Exempt = N and no premarket number; number not in the simplified form |
| GUD013 | ERROR | HCT/P and donation ID flags disagree |
| GUD014 | WARN | All five production identifier flags are `N` |
| GUD015 | ERROR | DM subject and DM DI different, but DM DI empty or equal to primary DI |
| GUD016 | ERROR | Duplicate primary DI in the file |
| GUD017 | WARN | Publish date earlier than `--today` (in `check`) |
| GUD018 | WARN | Support contact email does not match a simple form |
| PKG001 | ERROR | `package_di` fails its DI form or equals a primary DI |
| PKG002 | ERROR | `contains_di` is neither a primary DI nor another package DI |
| PKG003 | ERROR | `quantity` is not an integer >= 2 |
| PKG004 | ERROR | A loop in the contains graph (depth-first search); the message lists the loop |
| PKG005 | ERROR | Duplicate `package_di` |
| PKG006 | WARN | Package agency differs from the contained DI agency |
| PKG007 | WARN | `discontinue_date` set on a package of an In Commercial Distribution device that has no other active package |
| DIF001 | INFO | `diff`: a field changed |
| DIF002 | WARN | `diff`: a change in `issuing_agency`, `brand_name`, `version_model`, `device_count`, `labeler_duns`, `sterile_packaged`, or `latex_required` (may need a new DI) |

Each rule gives at most one finding per field. Findings sort by DI, ID, field. `packages` prints a tree per
primary DI: children sorted by DI, total units per package (product of quantities).

DI forms: GS1 = 14 digits with the GS1 mod 10 check digit. HIBCC = database form, 6 to 23 characters,
LIC (4) + PCN (1-18) + unit of measure (1 digit); modulo 43 only on `hibcc_label_form`
(test vector: `+A123BJC5D6E71` gives `G`). ICCBBA = exactly 16 characters A-Z/0-9.

## Design notes

- Standard library only. One `main` package; one file per concern: `di.go` (DI forms), `rules.go` (GUD rules),
  `packages.go` (PKG rules and trees), `diff.go`, `csvio.go` (CSV in and out), `report.go` (text, JSON, CSV),
  `samples.go` (synthetic set), `cli.go` (options and commands).
- `run(args, stdout, stderr) int` is the whole program, so tests call it in-process without a child process.
- Rules are plain functions over `Row` (`map[string]string`) that return `[]Finding`. Rule tables are slices
  of structs, so the order of checks and of messages is fixed.
- `pytext.go` gives the Python text behavior that the messages need: `repr()` quoting (`'x'`, or `"it's"`),
  `str.strip()` white space, and character counts in code points.
- The JSON writer is a small hand-written one: it keeps the key order of the original and escapes non-ASCII
  text as `\uXXXX`, the same bytes as Python `json.dumps(indent=2)`.
- Quantities and device counts use `math/big`, so very long digit strings give the same result as Python.
- Golden tests (`golden_test.go`) run 16 cases from `golden/cases.json` and compare the output and exit code
  with the output of the original. See `golden/README.md`.

## Differences from the original

- Error text on stderr differs in detail: an unreadable file says `cannot read <path>: <Go error text>`, and a
  usage error prints a one-line usage and `gudcheck: error: ...`, not the full argparse text. Exit codes are the same.
- Option names cannot be shortened (argparse accepts `--form` for `--format`); the `--` separator is not supported.
- A CSV file that Go `encoding/csv` cannot read (with lazy quotes) ends with exit 2; Python `csv` reads some of
  these files. A carriage return inside a quoted field becomes a line feed.
- `sample-data` write errors print `error: ...` and exit 1; the original ends with a Python traceback (also exit 1).
- `labeler_duns` and `gmdn_code` accept Unicode decimal digits (category Nd), as Python `str.isdigit()` does for
  these; Python also accepts a few other digit characters (for example superscripts). The `repr()` printable test
  uses Go `unicode.IsPrint`, which can differ from Python for rare characters.
- No rule, command, or output field was left out. The original has no HTML or SVG output.

## Limits

- One CSV file per command; no merge of several device files.
- Values are trimmed of outer spaces before the checks.
- Without `--today`, GUD017 uses the system date, so a sample run on a later date also gives GUD017 warnings.
- The premarket number pattern is a simplified form.
- Added and removed DIs from `diff` are not in the CSV output.

What it does not check: any network call or GUDID / AccessGUDID lookup; HL7 SPL or XML submission files; GMDN
term validity (only the 5-digit form); DUNS ownership; FDA product code or premarket number lookup; label images;
other reference table rules (for example package status and quantity against device count, storage and handling,
size elements, secondary DIs, direct marking exemptions, the full sterilization method list, FDA edit windows).

Rules are a subset of the public table; check the current FDA table before use.

No compliance claim: a clean run does not mean the GUDID will accept a record.

## References

- FDA guidance "Global Unique Device Identification Database (GUDID)", final, issued December 17, 2024;
  Appendix B, GUDID Data Elements Reference Table (December 17, 2024).
- FDA "UDI Formats by FDA-Accredited Issuing Agency", Version 1.4, September 1, 2025.
- 21 CFR Part 830 Subpart E (GUDID), eCFR. Section numbers only; edition not verified.
- GS1 General Specifications, Release 26.0, January 2026 (GTIN check digit, section 7.9).
- ANSI/HIBC 2.6-2016 Supplier Labeling Standard (primary data structure, modulo 43).

## Synthetic data

All data is synthetic. No real DIs, DUNS numbers, product codes, or brand names.

## License

MIT. Copyright (c) 2026 Andrew Myers. See `LICENSE`.
