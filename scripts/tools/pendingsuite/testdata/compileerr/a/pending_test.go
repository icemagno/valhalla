//go:build conformance_pending

package a

import "testing"

// Clause: IEEE 1516.1-2010 4.2
// Target: Sprint 2
func TestDoesNotCompile(t *testing.T) { undefinedSymbol() }
