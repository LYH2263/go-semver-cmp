
package semver

import (
	"strconv"
	"strings"
)

func parse(s string) (int, int, int) {
	parts := strings.Split(s, ".")
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	n := func(i int) int {
		v, _ := strconv.Atoi(parts[i])
		return v
	}
	return n(0), n(1), n(2)
}

func Less(a, b string) bool {
	am, an, ap := parse(a)
	bm, bn, bp := parse(b)
	if am != bm {
		return am < bm
	}
	if an != bn {
		return an < bn
	}
	return ap < bp
}
