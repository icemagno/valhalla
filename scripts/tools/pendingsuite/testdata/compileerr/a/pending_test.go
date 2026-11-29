//go:build conformance_pending

package a

import "testing"

// Cláusula: IEEE 1516.1-2010 4.2
// Destino: Sprint 2
func TestDoesNotCompile(t *testing.T) { undefinedSymbol() }
