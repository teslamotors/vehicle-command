package main

import "testing"

// The percent reaches the vehicle as an int32. int32(4294967376) is 80, so a wrapped value is not
// only wrong, it looks like an ordinary charge limit and nothing downstream can tell.
func TestParseChargeLimitRejectsValuesThatDoNotFit(t *testing.T) {
	for _, arg := range []string{"-1", "101", "4294967376", "5000000000"} {
		if _, err := parseChargeLimit(arg); err == nil {
			t.Errorf("parseChargeLimit(%q) accepted a value that does not fit", arg)
		}
	}
	for arg, want := range map[string]int32{"0": 0, "80": 80, "100": 100} {
		got, err := parseChargeLimit(arg)
		if err != nil {
			t.Errorf("parseChargeLimit(%q): %v", arg, err)
			continue
		}
		if got != want {
			t.Errorf("parseChargeLimit(%q) = %d, want %d", arg, got, want)
		}
	}
}

func TestParseChargingAmpsRejectsValuesThatDoNotFit(t *testing.T) {
	for _, arg := range []string{"-1", "5000000000"} {
		if _, err := parseChargingAmps(arg); err == nil {
			t.Errorf("parseChargingAmps(%q) accepted a value that does not fit", arg)
		}
	}
	for arg, want := range map[string]int32{"0": 0, "48": 48, "80": 80} {
		got, err := parseChargingAmps(arg)
		if err != nil {
			t.Errorf("parseChargingAmps(%q): %v", arg, err)
			continue
		}
		if got != want {
			t.Errorf("parseChargingAmps(%q) = %d, want %d", arg, got, want)
		}
	}
}
