//go:build conformance_pending

package a

import "testing"

// Cláusula: IEEE 1516.1-2010 7.17
// Destino: Sprint 7
func TestCleanPendingFails(t *testing.T) { t.Fatal("divergência conhecida") }
