// Command gudcheck checks device identifier (UDI-DI) records in CSV form against a fixed,
// documented subset of the public FDA GUDID data element rules. It runs offline and has no
// submission, upload, or lookup function.
//
// Exit codes: 0 = no ERROR, 1 = one or more ERROR, 2 = usage error, unreadable file, or bad header.
package main

import "os"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
