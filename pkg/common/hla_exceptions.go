package common

import "errors"

//go:generate go run ../../scripts/tools/exccodes -root ../..

// A tabela (ExceptionCode, constantes Exc* e nomes) está em hla_exceptions_gen.go, gerada por
// scripts/tools/exccodes a partir das exceções oficiais da IEEE 1516.1-2010.

// ErrInvalidExceptionCode reports an exception code outside the IEEE 1516.1-2010 table (0, "no
// exception", included) in an ErrorResponsePayload (T0.4.0.8, TM-032).
var ErrInvalidExceptionCode = errors.New("hla: exception code outside the IEEE 1516.1-2010 table")

// IsValid informa se o código pertence à tabela da IEEE 1516.1-2010.
func (c ExceptionCode) IsValid() bool {
	return c >= Exception2010First && int(c) <= exception2010Count
}

// Name devolve o nome da classe oficial da exceção, ou "" se o código não pertence à tabela.
func (c ExceptionCode) Name() string {
	if !c.IsValid() {
		return ""
	}
	return exception2010Names[c]
}

// ExceptionCodeByName devolve o código da exceção oficial com esse nome exato de classe.
func ExceptionCodeByName(name string) (ExceptionCode, bool) {
	for i := 1; i <= exception2010Count; i++ {
		if exception2010Names[i] == name {
			return ExceptionCode(i), true
		}
	}
	return ExceptionNone, false
}

// Exceptions2010 devolve todos os códigos da IEEE 1516.1-2010, em ordem crescente.
func Exceptions2010() []ExceptionCode {
	codes := make([]ExceptionCode, exception2010Count)
	for i := range codes {
		codes[i] = ExceptionCode(i + 1)
	}
	return codes
}
