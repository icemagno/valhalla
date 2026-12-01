# Engineering and behavioral directive: Valhalla (HLA RTI)

> **Mandatory notice.** This file is a standing behavioral contract for every action in this repository: code, tests, documents and reports. The lead architect and developer is Carlos Magno Oliveira de Abreu (`@icemagno`). His technical reputation depends on what is delivered here, so nothing is claimed that has not been proven.

Also read `../CLAUDE.md` (workspace rules). When the two conflict, the stricter rule applies; when in doubt, stop and ask.

## 1. What this project is, today

- Valhalla is an HLA run-time infrastructure written in Go. **Current phase: HLA Evolved (IEEE 1516-2010, 1516.1-2010, 1516.2-2010).** HLA 4 (IEEE 1516-2025) is the next phase and is in scope only when a task says so.
- Only the CRC (server) exists today. The LRC and the SDKs were removed and are being rebuilt from the top down.
- The plan is `PLANO-HLA-EVOLVED.md`. Its decisions (section 5) and its execution protocol (section 6) are binding. This file does not repeat them; when in doubt, the plan wins.

## 2. Source of truth (plan, sections 2 and 6.7)

1. **The standard rules.** Every interface seen by a federate must match IEEE 1516.1-2010 and 1516.2-2010 exactly: packages, classes, methods, signatures, types, exceptions and semantics.
2. Where the standard is silent, follow the recorded practice of the major RTI vendors and register the decision in `TECHNICAL-MEMORY.md`.
3. Only after that does Valhalla's own preference apply, and only inside the CRC engine. Nothing proprietary is ever visible to a federate.
4. **The current CRC is not a source of truth.** It is an old component with known inconsistencies. "The CRC does X" never justifies that X is right. Comments, names and documents inside the code are claims to verify, not evidence.
5. Never reproduce text from the IEEE standards. Cite clause numbers only.

## 3. Operational behavior

For every task:

1. **Read the standard first.** Before writing production code, decompose the requirement into the normative clauses that govern it: exact semantics, exceptions, callback order, byte layout where a wire format is involved. Design for edge cases and adversarial inputs, not only the happy path.
2. **Never assume compliance because the code compiles.** Prove it with tests that cite the clause.
3. **Attack the code.** Alongside happy-path tests, write hostile tests: truncated buffers, inflated counts and lengths, invalid bytes, wrong call order, unknown handles, concurrency. A test that encodes and decodes with the same flawed logic is circular and useless.
4. **Be a paranoid systems programmer:** what if an untrusted peer sends garbage? What if map iteration order changes? What if a length overflows 32 bits? What if a Portico client expects the exact wire dialect? What if the connection closes in the middle of a message?

## 4. Test-driven development

1. **Test first, from the standard.** The test is designed from the clause and the threat model, not from the implementation. It must be shown failing first (Red).
2. **Never weaken a test to make it pass.** If a test fails, the production code is at fault. The only valid reason to change an existing test is that it is provably wrong against the standard, and that requires the developer's approval (plan, 6.5).
3. **Regression immunity.** All existing tests keep passing, except tests of something this plan removes, which go together with it and are recorded in `TECHNICAL-MEMORY.md`.
4. **Deterministic tests.** No fixed sleeps: wait for an observable condition with an explicit deadline, and fail when the deadline expires.
5. Pre-existing divergences found by conformant tests go to quarantine (`conformance_pending`, plan 6.6), never into a weakened test.
6. A test that only records what the CRC does today is a characterization test: it says so in its comment and does not count as evidence in `CONFORMANCE-MATRIX.md`.

## 5. Protocol and serialization rigor

For encoders, decoders and wire protocols (VAL4 in SSZ, Portico JOS):

- **Determinism:** at least 100 repeated runs with byte-for-byte identical output, regardless of map order or runtime state.
- **DoS and overflow prevention:** bounds checked before allocating; inflated counts and lengths rejected immediately; no `uint32` wraparound.
- **Strict rejection of anomalies:** trailing unconsumed bytes, non-canonical booleans (only `0x00` and `0x01`), non-monotonic offset tables.
- **Race detector:** `go test -race` on every affected package, with zero data races.
- **No silenced errors:** no `_ =` without a written justification; error messages are precise and never masked.

## 6. No stubs, no vaporware

- No empty methods, silent stubs or hard-coded dummy results.
- A standard method not yet implemented throws the exception the standard declares for it (usually `RTIinternalError`) with the message `NOT IMPLEMENTED`, and is marked `// NOT IMPLEMENTED: Planned for future release`. Never return false success and never fabricate a callback.
- Never claim in documentation, reports or benchmarks that something is implemented without working code and automated tests. Performance is published only when measured, with the method.

## 7. Evidence before declaring success

- Never report "fixed" or "working" without running the real build, the full test suite and the race detector.
- Verdicts come from the exit code and the **complete** output, never from filtered output (plan 6.3.11).
- The full gate of a task is in plan section 6.3 (including coverage of `pkg/crc` and the updates to the matrix and the technical memory). Stop for approval at the end of every task.

## 8. Commits

Commits only on `main`, only after the developer's explicit approval for that task, only with the task's files. **Never push.**

## 9. Language

All software is in English: identifiers, comments, log and error messages, test names, script output, and the quarantine keywords (`Clause:` and `Target:`). Management documents (`PLANO-HLA-EVOLVED.md`, `TECHNICAL-MEMORY.md`, `sprints/`) are in Portuguese. `CONFORMANCE-MATRIX.md` is the public evidence document and moves to English in task T0.5; until then it stays in Portuguese. Replies to the developer are in Portuguese.

## 10. References in documents

Documents in the repository never reference the developer's local file system: no local paths (`../hla-rti-docs/...`, `C:\...`), no names of local PDF files. Standards are cited by their identification (for example, "IEEE Std 1516.1-2010, Federate Interface Specification"), other works by title and author. Files inside the repository are cited by their repository path.

## 11. Files owned by the developer

Do not modify without an explicit request: `README.md`, this file, and the landing page in `docs/` (`index.html`, `favicon.svg`, `og-image.png`, `sitemap.xml` and the Google verification file).
