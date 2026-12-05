package main

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// PackageColumns are the header columns of packages.csv.
var PackageColumns = []string{"package_di", "issuing_agency", "contains_di", "quantity", "package_type",
	"discontinue_date"}

// findCycles returns each cycle of the graph once, rotated to start at its smallest node.
// It walks the nodes in sorted order with a depth-first search and a path stack.
func findCycles(edges map[string][]string) [][]string {
	var cycles [][]string
	seen := map[string]bool{}
	state := map[string]int{} // 1 = on the current path, 2 = done
	var path []string

	var visit func(node string)
	visit = func(node string) {
		state[node] = 1
		path = append(path, node)
		for _, child := range edges[node] {
			switch state[child] {
			case 1:
				start := 0
				for path[start] != child {
					start++
				}
				raw := path[start:]
				low := 0
				for i, x := range raw {
					if x < raw[low] {
						low = i
					}
				}
				loop := make([]string, 0, len(raw)+1)
				loop = append(append(loop, raw[low:]...), raw[:low]...)
				if key := strings.Join(loop, "\x00"); !seen[key] {
					seen[key] = true
					cycles = append(cycles, loop)
				}
			case 0:
				visit(child)
			}
		}
		path = path[:len(path)-1]
		state[node] = 2
	}

	for _, node := range sortedKeys(edges) {
		if state[node] == 0 {
			visit(node)
		}
	}
	return cycles
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// deviceOf follows contains_di links up to a primary DI. It gives "" for a loop or a dead end.
func deviceOf(packageDI string, contains map[string]string, primary map[string]Row) string {
	node := packageDI
	for i := 0; i < 50; i++ {
		if _, ok := primary[node]; ok {
			return node
		}
		next, ok := contains[node]
		if !ok {
			return ""
		}
		node = next
	}
	return ""
}

// checkPackages returns the PKG001-PKG007 findings.
func checkPackages(devices, packages []Row) []Finding {
	var out []Finding
	primary := map[string]Row{} // first row per primary DI
	for _, d := range devices {
		if _, ok := primary[d["primary_di"]]; !ok {
			primary[d["primary_di"]] = d
		}
	}
	delete(primary, "")

	contains := map[string]string{} // first row per package DI
	agencyOf := map[string]string{}
	for di, d := range primary {
		agencyOf[di] = d["issuing_agency"]
	}
	edges := map[string][]string{}
	firstRow := map[string]int{}
	for i, p := range packages {
		pdi := p["package_di"]
		if _, ok := contains[pdi]; !ok {
			contains[pdi] = p["contains_di"]
			firstRow[pdi] = i + 1
		}
		if _, ok := agencyOf[pdi]; !ok {
			agencyOf[pdi] = p["issuing_agency"]
		}
		edges[pdi] = append(edges[pdi], p["contains_di"])
	}

	for i, p := range packages {
		n := i + 1
		pdi, agency, cdi, qty := p["package_di"], p["issuing_agency"], p["contains_di"], p["quantity"]
		add := func(rule, sev, field, msg string) {
			out = append(out, Finding{pdi, rule, sev, field, msg, n})
		}

		// PKG001: package DI form, and not a primary DI.
		if _, isPrimary := primary[pdi]; isPrimary {
			add("PKG001", Error, "package_di", "package_di equals a primary DI")
		} else if !isAgency(agency) {
			add("PKG001", Error, "package_di", fmt.Sprintf("issuing_agency %s is not one of %s",
				repr(agency), strings.Join(Agencies, ", ")))
		} else if msg := checkDI(agency, pdi); msg != "" {
			add("PKG001", Error, "package_di", msg)
		}

		// PKG002: the contained DI must exist.
		_, inPrimary := primary[cdi]
		_, inPackages := contains[cdi]
		if !inPrimary && !inPackages {
			add("PKG002", Error, "contains_di",
				fmt.Sprintf("contains_di %s is neither a primary DI nor a package DI", repr(cdi)))
		}

		// PKG003: a package holds more than one of its contents.
		if !intAtLeast(qty, 2) {
			add("PKG003", Error, "quantity", fmt.Sprintf("quantity %s is not an integer >= 2", repr(qty)))
		}

		// PKG005: duplicate package DI.
		if firstRow[pdi] != n {
			add("PKG005", Error, "package_di", fmt.Sprintf("duplicate package_di; first seen in data row %d", firstRow[pdi]))
		}

		// PKG006: agency of package and contents differ.
		if child := agencyOf[cdi]; child != "" && child != agency {
			add("PKG006", Warn, "issuing_agency",
				fmt.Sprintf("package agency %s differs from contained DI agency %s", agency, child))
		}
	}

	// PKG004: loops, reported once on the smallest DI of the loop.
	for _, loop := range findCycles(edges) {
		head := loop[0]
		out = append(out, Finding{head, "PKG004", Error, "contains_di",
			"loop: " + strings.Join(append(loop, head), " -> "), firstRow[head]})
	}

	// PKG007: a discontinued package that leaves an in-distribution device with no active package.
	type item struct {
		n int
		p Row
	}
	byDevice := map[string][]item{}
	for i, p := range packages {
		if dev := deviceOf(p["package_di"], contains, primary); dev != "" {
			byDevice[dev] = append(byDevice[dev], item{i + 1, p})
		}
	}
	for _, dev := range sortedKeys(byDevice) {
		if primary[dev]["distribution_status"] != inDist {
			continue
		}
		items := byDevice[dev]
		for _, it := range items {
			if it.p["discontinue_date"] == "" {
				continue
			}
			othersActive := false
			for _, o := range items {
				if o.n != it.n && o.p["discontinue_date"] == "" {
					othersActive = true
				}
			}
			if !othersActive {
				out = append(out, Finding{it.p["package_di"], "PKG007", Warn, "discontinue_date",
					fmt.Sprintf("device %s is In Commercial Distribution but has no other active package", dev), it.n})
			}
		}
	}
	return out
}

// treeLines returns the package tree under one primary DI. Children sort by DI;
// units are the product of the quantities down the tree ("?" when a quantity is not a number).
func treeLines(primaryDI string, packages []Row) []string {
	children := map[string][]Row{}
	for _, p := range packages {
		children[p["contains_di"]] = append(children[p["contains_di"]], p)
	}
	lines := []string{"Package tree " + primaryDI}

	var walk func(di string, units *big.Int, depth int, path map[string]bool)
	walk = func(di string, units *big.Int, depth int, path map[string]bool) {
		kids := append([]Row(nil), children[di]...)
		sort.SliceStable(kids, func(i, j int) bool { return kids[i]["package_di"] < kids[j]["package_di"] })
		for _, p := range kids {
			pdi, qty := p["package_di"], p["quantity"]
			var total *big.Int
			if q, ok := bigInt(qty); ok && units != nil {
				total = new(big.Int).Mul(units, q)
			}
			shown := "?"
			if total != nil {
				shown = total.String()
			}
			lines = append(lines, fmt.Sprintf("%s%s  %s  x%s  (%s units)",
				strings.Repeat("  ", depth), pdi, p["package_type"], qty, shown))
			if !path[pdi] { // stop at a loop
				next := map[string]bool{pdi: true}
				for k := range path {
					next[k] = true
				}
				walk(pdi, total, depth+1, next)
			}
		}
	}
	walk(primaryDI, big.NewInt(1), 1, map[string]bool{primaryDI: true})
	return lines
}

// allTrees returns the tree lines of each primary DI that has a package, sorted by DI.
func allTrees(devices, packages []Row) []string {
	hasPkg := map[string]bool{}
	for _, p := range packages {
		hasPkg[p["contains_di"]] = true
	}
	dis := map[string]bool{}
	for _, d := range devices {
		if hasPkg[d["primary_di"]] {
			dis[d["primary_di"]] = true
		}
	}
	var lines []string
	for _, di := range sortedKeys(dis) {
		lines = append(lines, treeLines(di, packages)...)
	}
	return lines
}
