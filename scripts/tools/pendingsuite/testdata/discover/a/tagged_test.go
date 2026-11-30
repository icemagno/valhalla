//go:build conformance_pending

package a

import "testing"

// TestTagged checks divergence X.
//
// Clause: IEEE 1516.1-2010 7.17
// Clause: IEEE 1516.1-2010 7.18
// Target: Sprint 7
func TestTagged(t *testing.T) {}

type helper struct{}

// A method with a test name is not a test.
func (helper) TestMethod(t *testing.T) {}

// A name with a lower case letter after "Test" is not a test.
func Testlower(t *testing.T) {}

// A wrong signature is not a test.
func TestWrongSignature(x int) {}

// Two parameters are not a test.
func TestTwoParams(t *testing.T, x int) {}

func BenchmarkNotATest(b *testing.B) {}
