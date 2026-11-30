package main

// portugueseWords are whole words that mark Portuguese text. The list is the seed of the measurement filter
// of T0.4.0.10.5a to 5c (TM-038) plus the words that only the complete reviews found (TM-051, TM-052).
// Short words shared with names and English text ("de", "da", "com", "em", "para", "que") are left out on
// purpose: they gave false positives (import paths, "de-interleaves", the author's name).
//
// This file is a recorded exception of the check (repoExceptions): it holds only the Portuguese words, the
// Portuguese accented letters and the exceptions, whose texts are Portuguese on purpose.
var portugueseWords = []string{
	"nao", "invalido", "invalida", "erro", "falha", "conexao", "mensagem", "tamanho", "campo",
	"esperado", "esperada", "esperava", "recebido", "obtido", "obtida", "obteve", "deveria",
	"verificar", "testar", "validar", "construir", "criar", "enviar", "envia", "enviando", "recebe",
	"responde", "lendo", "cabecalho", "dados", "objeto", "classe", "bloco", "curto", "demais", "pular",
	"ler", "gravar", "nulo", "nula", "vazio", "vazia", "apos", "antes", "quando", "porque", "nunca",
	"sempre", "cada", "todos", "todas", "ainda", "apenas", "variavel", "incorreto", "incorreta",
	"incorretos", "divergente", "inesperado", "inesperada", "maximo", "minimo", "preambulo",
	"vulnerabilidade", "simula", "legado", "nativo", "federado", "federados", "federacao",
	"hierarquia", "atributo", "atributos", "ambiguidade", "ingressar", "conquistar", "conectar",
	"assina", "assinar", "assinantes", "destinatarios", "disparo", "servidor", "cliente", "resposta",
	"prontidao", "decisao", "clausula", "destino", "somente", "tambem", "entao", "porem", "pois",
	"puro", "alerta", "ocorrido", "critica", "ignorado", "projeto",
}

// accentClass matches the Portuguese accented letters.
const accentClass = `[áàâãéêíóôõúüçÁÀÂÃÉÊÍÓÔÕÚÜÇ]`

// repoExceptions are the recorded exceptions of this repository, each with its reason.
var repoExceptions = []Exception{
	{Path: "scripts/tools/langcheck/words.go", Reason: "the list of Portuguese words of the check itself"},
	{Path: "scripts/tools/langcheck/langcheck_test.go", Reason: "Portuguese samples that the check must flag"},
	{Path: "scripts/tools/pendingsuite/discover.go", Contains: "Destino",
		Reason: "pre-English quarantine keywords, rejected on purpose (TM-034)"},
	{Path: "scripts/tools/pendingsuite/pendingsuite_test.go", Contains: "Destino:",
		Reason: "pre-English quarantine keywords, rejected on purpose (TM-034)"},
	{Path: "scripts/tools/pendingsuite/pendingsuite_test.go", Contains: "usula:",
		Reason: "pre-English quarantine keywords, rejected on purpose (TM-034)"},
	{Path: "scripts/tools/pendingsuite/testdata/violations/v/rules_test.go", Contains: "usula:",
		Reason: "fixture with the pre-English quarantine keywords (TM-034)"},
	{Path: "scripts/tools/pendingsuite/testdata/violations/v/rules_test.go", Contains: "Destino:",
		Reason: "fixture with the pre-English quarantine keywords (TM-034)"},
	{Path: "pkg/crc/core/merkle_tree_test.go",
		Reason: "removed with the Merkle state tree in T2a.0b (R8, TM-042); left out of T0.4.0.10.5b (TM-051)"},
}
