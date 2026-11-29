//go:build conformance_pending

package a

import "testing"

// Cláusula: IEEE 1516.1-2010 4.2
// Destino: Sprint 2
func TestPendingFails(t *testing.T) { t.Fatal("divergência simulada") }

// Cláusula: IEEE 1516.1-2010 4.3
// Destino: Sprint 2
func TestPendingPasses(t *testing.T) {}

// Cláusula: IEEE 1516.1-2010 4.5
// Destino: Sprint 3
func TestPendingSkips(t *testing.T) { t.Skip("pulado") }

// Cláusula: IEEE 1516.1-2010 4.6
// Destino: Sprint 3
func TestPendingWithSubtests(t *testing.T) {
	t.Run("sub", func(t *testing.T) { t.Fatal("subteste falhou") })
}
