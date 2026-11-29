package a

import "testing"

// Teste fora da quarentena: não pode ser executado pela suíte conformance_pending.
func TestPlainMustNotRun(t *testing.T) { t.Fatal("teste fora da quarentena foi executado") }
