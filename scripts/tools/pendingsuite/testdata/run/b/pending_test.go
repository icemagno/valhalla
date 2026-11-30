//go:build conformance_pending

package b

import "testing"

// Clause: IEEE 1516.1-2010 6.8
// Target: Sprint 4
func TestPendingPanics(t *testing.T) { panic("boom") }

// Clause: IEEE 1516.1-2010 6.9
// Target: Sprint 4
func TestPendingAfterPanic(t *testing.T) {}
