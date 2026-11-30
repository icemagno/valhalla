//go:build conformance_pending

package a

import "testing"

// Clause: IEEE 1516.1-2010 4.2
// Target: Sprint 2
func TestPendingFails(t *testing.T) { t.Fatal("simulated divergence") }

// Clause: IEEE 1516.1-2010 4.3
// Target: Sprint 2
func TestPendingPasses(t *testing.T) {}

// Clause: IEEE 1516.1-2010 4.5
// Target: Sprint 3
func TestPendingSkips(t *testing.T) { t.Skip("skipped") }

// Clause: IEEE 1516.1-2010 4.6
// Target: Sprint 3
func TestPendingWithSubtests(t *testing.T) {
	t.Run("sub", func(t *testing.T) { t.Fatal("subtest failed") })
}
