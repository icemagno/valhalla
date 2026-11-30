//go:build conformance_pending

package a

import "testing"

// Clause: IEEE 1516.1-2010 7.17
// Target: Sprint 7
func TestCleanPendingFails(t *testing.T) { t.Fatal("known divergence") }
