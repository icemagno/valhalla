//go:build conformance_pending

package a

import "testing"

// TestTagged verifica a divergência X.
//
// Cláusula: IEEE 1516.1-2010 7.17
// Cláusula: IEEE 1516.1-2010 7.18
// Destino: Sprint 7
func TestTagged(t *testing.T) {}

type helper struct{}

// Método com nome de teste não é teste.
func (helper) TestMethod(t *testing.T) {}

// Nome com minúscula após "Test" não é teste.
func Testlower(t *testing.T) {}

// Assinatura errada não é teste.
func TestWrongSignature(x int) {}

// Dois parâmetros não é teste.
func TestTwoParams(t *testing.T, x int) {}

func BenchmarkNotATest(b *testing.B) {}
