
package semver

import "testing"

func TestTenGtNine(t *testing.T) {
	if Less("10.0.0", "9.0.0") {
		t.Fatal("10.0.0 should not be < 9.0.0")
	}
	if !Less("9.0.0", "10.0.0") {
		t.Fatal("9 < 10")
	}
}
