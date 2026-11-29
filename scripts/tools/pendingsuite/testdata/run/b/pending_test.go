//go:build conformance_pending

package b

import "testing"

// Cláusula: IEEE 1516.1-2010 6.8
// Destino: Sprint 4
func TestPendingPanics(t *testing.T) { panic("boom") }

// Cláusula: IEEE 1516.1-2010 6.9
// Destino: Sprint 4
func TestPendingAfterPanic(t *testing.T) {}
