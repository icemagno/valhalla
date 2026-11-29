// Command pendingsuite executa e verifica a suíte em quarentena conformance_pending
// (PLANO-HLA-EVOLVED.md, seção 6.6). Ferramenta interna de desenvolvimento: nunca faz parte de
// nenhum binário distribuído (garantido pelos testes de scripts/tools/distguard).
//
// Uso (a partir da raiz do repositório):
//
//	scripts\test-conformance-pending.bat [-v]
//	scripts/test-conformance-pending.sh  [-v]
//	go run ./scripts/tools/pendingsuite [-root DIR] [-matrix ARQUIVO] [-v]
//
// Opções:
//
//	-root    raiz do módulo (padrão: o diretório com go.mod mais próximo do diretório atual)
//	-matrix  matriz de conformidade (padrão: <root>/CONFORMANCE-MATRIX.md)
//	-v       envia a saída bruta do go vet e do go test para stderr
//
// O que faz:
//
//  1. Encontra os arquivos _test.go que só compilam com a tag conformance_pending e as funções de
//     teste neles, com as mesmas exclusões do padrão ./... .
//  2. Verifica as regras 6.6: a tag isola o arquivo da suíte padrão e não depende de plataforma;
//     //go:build e // +build não divergem; cada teste tem no comentário que o precede uma linha
//     "Cláusula: IEEE 1516.1-2010 n.m" (ou 1516.2-2010) e uma linha "Destino: Sprint N" (ou Na) ou
//     "Destino: TN.M" (ou TNa.M); o nome do teste aparece na CONFORMANCE-MATRIX.md.
//  3. Executa go vet -tags conformance_pending ./... .
//  4. Executa, pacote por pacote, só os testes em quarentena:
//     go test -race -count=1 -json -tags conformance_pending -run '^(...)$' <pacote>.
//  5. Imprime em stdout um relatório determinístico (sem tempos nem caminhos absolutos).
//
// Código de saída: 0 quando as regras valem e tudo compila (falhas dos testes em quarentena são
// esperadas; teste que passa inesperadamente é destacado e exige resolução pela regra de parada
// antes da aprovação da sprint); 1 em violação de regra, erro de compilação, falha do vet, teste
// pulado ou sem resultado; 2 em erro de operação (go.mod ou matriz ausente, arquivo malformado).
// Pelo invólucro com "go run", qualquer código diferente de 0 chega como 1.
package main

import (
	"errors"
	"flag"
	"fmt"
	"go/build"
	"io"
	"os"
	"path/filepath"
)

// Options configura uma execução.
type Options struct {
	Root   string
	Matrix string
}

// stickyWriter guarda o primeiro erro de escrita da saída de diagnóstico. RunVet e RunPending
// escrevem nela sem interromper a execução; Execute devolve o erro guardado ao final.
type stickyWriter struct {
	w   io.Writer
	err error
}

func (s *stickyWriter) Write(p []byte) (int, error) {
	if s.err != nil {
		return 0, s.err
	}
	n, err := s.w.Write(p)
	if err == nil && n < len(p) {
		err = io.ErrShortWrite
	}
	s.err = err
	return n, err
}

// Execute roda a verificação completa e devolve o relatório e o código de saída.
// raw recebe a saída bruta do go vet e do go test (nil descarta); erro de escrita em raw é erro de operação.
func Execute(opts Options, raw io.Writer) (string, int, error) {
	var sticky *stickyWriter
	if raw != nil {
		sticky = &stickyWriter{w: raw}
		raw = sticky
	}
	report, code, err := execute(opts, raw)
	if err == nil && sticky != nil && sticky.err != nil {
		return "", 2, fmt.Errorf("saída de diagnóstico: %w", sticky.err)
	}
	return report, code, err
}

func execute(opts Options, raw io.Writer) (string, int, error) {
	matrix, err := os.ReadFile(opts.Matrix)
	if err != nil {
		return "", 2, fmt.Errorf("matriz de conformidade: %w", err)
	}
	tests, viols, err := Discover(opts.Root, build.Default)
	if err != nil {
		return "", 2, err
	}
	viols = append(viols, CheckRules(tests, string(matrix))...)
	sortViolations(viols)

	vetOK, vetOut, err := RunVet(opts.Root, raw)
	if err != nil {
		return "", 2, err
	}
	var run RunResult
	if len(tests) > 0 {
		if run, err = RunPending(opts.Root, tests, raw); err != nil {
			return "", 2, err
		}
	}
	r := Report{Tests: tests, Violations: viols, VetOK: vetOK, VetOutput: vetOut, Run: run}
	return FormatReport(r), r.ExitCode(), nil
}

func findModuleRoot(start string) (string, error) {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("nenhum go.mod encontrado a partir de %s", start)
		}
		dir = parent
	}
}

// run executa a ferramenta. As mensagens de erro vão para stderr; se a própria escrita em stderr
// falhar não há canal restante para reportá-la, e o código de saída diferente de 0 ainda a sinaliza.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pendingsuite", flag.ContinueOnError)
	fs.SetOutput(stderr)
	root := fs.String("root", "", "raiz do módulo")
	matrix := fs.String("matrix", "", "matriz de conformidade")
	verbose := fs.Bool("v", false, "saída bruta do go vet e do go test em stderr")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "pendingsuite: argumentos inesperados: %v\n", fs.Args())
		return 2
	}
	if *root == "" {
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintf(stderr, "pendingsuite: %v\n", err)
			return 2
		}
		if *root, err = findModuleRoot(wd); err != nil {
			fmt.Fprintf(stderr, "pendingsuite: %v\n", err)
			return 2
		}
	}
	if *matrix == "" {
		*matrix = filepath.Join(*root, "CONFORMANCE-MATRIX.md")
	}
	var raw io.Writer
	if *verbose {
		raw = stderr
	}
	report, code, err := Execute(Options{Root: *root, Matrix: *matrix}, raw)
	if err != nil {
		fmt.Fprintf(stderr, "pendingsuite: %v\n", err)
		return code
	}
	if _, err := io.WriteString(stdout, report); err != nil {
		fmt.Fprintf(stderr, "pendingsuite: escrevendo o relatório: %v\n", err)
		return 2
	}
	return code
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
