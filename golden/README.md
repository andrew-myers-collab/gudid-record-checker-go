# Golden files

These files come from the original Python program `gudid-record-checker`, run on this computer
with Python 3.14 on 2026-12-04. Nothing here is hand-written expected output.

- `inputs/devices.csv`, `inputs/packages.csv`, `inputs/devices_v2.csv`: the synthetic sample set of the original.
- `inputs/devices_clean.csv`: the header and the first three sample rows (one GS1, one HIBCC, one ICCBBA DI). Clean case.
- `inputs/edge_devices.csv`, `inputs/edge_packages.csv`: synthetic edge rows made for the port. They fire the rules
  that the sample set does not fire (GUD001 with no DI, GUD002 label and length forms, GUD005, GUD009, GUD011,
  GUD017, GUD018, PKG001, PKG006, PKG007), and hold a non-ASCII brand name, a quoted comma, a single quote,
  and a quantity that is not a number (tree units "?").
- `cases.json`: one entry per case: the command arguments, the exit code of the original, and the expected file.
- `expected/`: the standard output of the original for each case. Line ends are LF.

16 cases: clean, planted defects (text, JSON, CSV), packages (text, JSON), diff (text, JSON), edge (check text,
JSON, CSV; packages; diff with added and removed DIs), and the demo. `golden_test.go` runs each case through the
port and compares the output and the exit code.
