package a

import "testing"

// Test outside the quarantine: the conformance_pending suite must not run it.
func TestPlainMustNotRun(t *testing.T) { t.Fatal("test outside the quarantine was run") }
