package catalog

import "testing"

func TestLookupProfiles(t *testing.T) {
	lookup := NewLookup()
	if lookup.Count() < 3 {
		t.Fatal("expected catalog profiles")
	}
	if !lookup.InRange("thermo-01", 20) {
		t.Fatal("expected value in range")
	}
	if !CheckCompatibility("thermo-01", "C").IsValid() {
		t.Fatal("expected unit compatibility")
	}
}
