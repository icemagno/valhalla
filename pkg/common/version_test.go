package common

import "testing"

// The standard that Valhalla implements in the current phase is HLA Evolved (plan, section 2; claude.md,
// section 1). StandardVersion is printed in the banner of the executable and returned by /api/v1/status of
// the Web gateway, so it must not claim a standard that is not implemented (T0.4.0.10.7, TM-054).
func TestStandardVersion_IsHLAEvolved(t *testing.T) {
	if want := "IEEE 1516-2010 (HLA Evolved)"; StandardVersion != want {
		t.Fatalf("StandardVersion = %q, want %q", StandardVersion, want)
	}
}
