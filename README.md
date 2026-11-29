# Project Valhalla

<p align="center">
  <img src="assets/logo.svg" alt="Project Valhalla Logo" width="200" height="200" />
</p>

<p align="center">
  <strong>A High Level Architecture (HLA) Run-Time Infrastructure written in Go — under construction.</strong><br>
  <em>Current target: IEEE 1516-2010 (HLA Evolved). Next target: IEEE 1516-2025 (HLA 4).</em>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache_2.0-orange.svg" alt="License: Apache 2.0"></a>
  <img src="https://img.shields.io/badge/Go-1.25-00ADD8.svg" alt="Go 1.25">
  <img src="https://img.shields.io/badge/HLA_Evolved_(IEEE_1516--2010)-in_development-yellow.svg" alt="HLA Evolved: in development">
  <img src="https://img.shields.io/badge/HLA_4_(IEEE_1516--2025)-planned-lightgrey.svg" alt="HLA 4: planned">
  <img src="https://img.shields.io/badge/status-pre--alpha-red.svg" alt="Status: pre-alpha">
</p>

---

## What this project is

Project Valhalla is a Run-Time Infrastructure (RTI) for the High Level Architecture, the IEEE standard for distributed simulation. It is developed by Carlos Magno Oliveira de Abreu.

The goal is an RTI that is **strictly conformant** to the standard: federates see only the official HLA APIs, with no proprietary methods, types or extensions. Valhalla's own technology (its matching, spatial and state-verification engine and its binary protocol) lives exclusively inside the RTI, behind the standard interfaces.

**The project is not usable by HLA federates yet.** The server side (the Central RTI Component) exists; the client side (the Local RTI Component and the Java/C++ APIs) is being rebuilt from scratch. See [Current status](#current-status).

---

## Current status

*As of 29 November 2026.*

| Component | State |
| :--- | :--- |
| **CRC** (Central RTI Component, server) | Exists. Covers roughly 48 of the 201 services and callbacks of IEEE 1516.1-2010, by static analysis of the code; this figure is being confirmed by tests (see [`CONFORMANCE-MATRIX.md`](CONFORMANCE-MATRIX.md)). |
| **LRC** (Local RTI Component, client library) | Does not exist. The previous implementation was removed and is being rebuilt. |
| **Java SDK** (`hla.rti1516e`) | Does not exist. Planned. |
| **C++ SDK** | Does not exist. Planned. |
| **MOM** (Management Object Model) | Not implemented. |
| **Save / Restore** | Not implemented. |
| **HLA 4 (IEEE 1516-2025)** | Not started. Planned after HLA Evolved. |

The work follows a sprint plan with explicit quality gates ([`PLANO-HLA-EVOLVED.md`](PLANO-HLA-EVOLVED.md), in Portuguese). The project is currently in **Sprint 0**: verifying and mapping the existing CRC before any new client code is written.

---

## What exists today

### The CRC

A single Go binary (`cmd/valhalla-crc`) with no third-party Go dependencies. It accepts connections in separate protocol dialects:

- **VAL4**: Valhalla's internal binary protocol between its own LRC and the CRC, using an SSZ-based serializer. It is an implementation detail, never exposed to federates. Error reporting is being migrated to one numeric code per official exception of IEEE 1516.1-2010.
- **Portico (Java Object Serialization)**: a gateway that speaks the wire protocol of the open-source Portico RTI.
- **Web (JSON over WebSocket)**: a legacy gateway that is **not part of the HLA standard**. It will be removed as a way for federates to access the RTI; the web dashboard will remain only as a read-only operations tool.

### The internal engine (`pkg/crc/core`)

These are internal data structures of the CRC. No performance figures are published for them at this time (see [Measurements](#measurements)).

- **Euler Tour indexing** of the object and interaction class hierarchies.
- **Bitsets** for attribute interest matching.
- **SSZ serialization and Merkle trees** for internal state verification.
- **Morton (Z-order) codes** for spatial filtering. Today the DDM is fed by non-standard spatial messages; making DDM fully conformant to IEEE 1516.1-2010 clause 9, with Morton codes used only internally, is a planned sprint.
- A **time manager** and an **ownership manager** (unconditional divestiture and acquisition only, at this time).

### FOM handling (`pkg/metamodel`)

A parser for modular FOMs in the IEEE 1516-2010 format, exercised by tests against the SISO RPR-FOM v2.0 modules and the IEEE Restaurant example FOM.

---

## Measurements

Only figures measured during the current development phase are listed. Each one states how and when it was obtained.

| What | Result | How / when |
| :--- | :--- | :--- |
| CRC test suite | All 14 packages pass with the Go race detector, 0 `go vet` warnings | `scripts/test-all.bat`, Sprint 0, 29 Nov 2026 |
| Test stability | No test changed result across 20 repeated runs of the network- and timing-sensitive packages; no data races | Sprint 0 baseline, 29 Nov 2026 |
| Test coverage | `pkg/crc` 30.3%; `pkg/common` 64.3%; `pkg/crc/portico/wire` 65.5% | `go test -cover`, Sprint 0, 29 Nov 2026 |
| Portico wire compatibility | Valhalla's Portico codec, acting as a client, completed join, synchronization point achieved and resign against a real **Portico 3.0.0** executive, which accepted all three control messages | `scripts/test-live-portico`, Sprint 0, 29 Nov 2026 |

The Portico result covers control messages only. Interoperability for objects, attributes and interactions in mixed federations has not been verified in this phase.

**Performance:** no latency or throughput benchmark has been measured on the current architecture. Figures published in earlier versions of this README were obtained with a client stack that has since been removed, and they have been withdrawn. New benchmarks will be published only after they are measured on the rebuilt stack.

---

## Design principles

1. **The standard comes first.** Every interface a federate sees follows IEEE 1516-2010 exactly (later, IEEE 1516-2025).
2. **Where the standard is silent**, follow the practice of the major RTI vendors, and record the decision.
3. **Valhalla's own technology stays inside the RTI.** SSZ, Morton codes and Merkle trees are implementation details of the CRC and LRC, never part of the federate API.
4. **Test-driven, adversarial, evidence-based.** Tests are written from the standard before the code; no stubs that pretend to work; nothing is declared done without real command output.

---

## Target architecture

```
Federate (Java or C++)
   │  official HLA API only (hla.rti1516e / RTI/)
   ▼
SDK  ── official API + standard data encoders, logical time, handles
   │  internal bridge (not public)
   ▼
LRC  ── Go library: session, request/response, callback delivery
   │  VAL4 (internal protocol, SSZ)
   ▼
CRC  ── message handlers → internal engine (Euler Tour, bitsets, Morton, Merkle)
```

Only the CRC exists today.

---

## Roadmap

The detailed plan, with tasks and quality gates, is in [`PLANO-HLA-EVOLVED.md`](PLANO-HLA-EVOLVED.md). In summary:

| Sprint | Scope |
| :--- | :--- |
| 0 | Verify and map the existing CRC (in progress) |
| 1 | Java SDK without network: official API, data encoders, logical time, handles |
| 2a / 2b | New LRC in Go; internal bridge and first end-to-end connection |
| 3 | Federation management |
| 4 | Declaration and object management; mixed federations with Portico |
| 5 | Standard-conformant DDM, with Morton codes internal to the CRC |
| 6 | Time management |
| 7 | Full ownership management |
| 8 | Support services |
| 9 | MOM |
| 10 | Save and restore |
| 11 | C++ SDK |
| 12 | CRC cleanup and documentation |
| 13 | Acceptance, including NATO IVCT test suites for HLA Evolved |

After HLA Evolved: HLA 4 (IEEE 1516-2025), including its new services and the Federate Protocol.

---

## Repository layout

```
valhalla/
├── cmd/valhalla-crc/        CRC server entry point
├── pkg/
│   ├── crc/                 CRC: sessions, dialect handlers, domain services
│   │   ├── core/            internal engine
│   │   └── portico/         Portico wire codec and transport
│   ├── common/              VAL4 protocol, payloads, SSZ, exception codes
│   ├── metamodel/           FOM parser
│   └── logger/              asynchronous logger
├── test/                    integration tests and FOM test resources
├── scripts/                 build, test and verification scripts; development tools in scripts/tools/
├── sprints/                 sprint decompositions, baselines and reports
├── docs/                    official machine-readable files of IEEE 1516.1-2010 and 1516.2-2010
├── start-portico.sh/.bat    starts the reference Portico executive for interoperability tests
├── PLANO-HLA-EVOLVED.md     project plan
├── CONFORMANCE-MATRIX.md    standard services vs. current implementation
├── TECHNICAL-MEMORY.md      engineering log
├── LICENSE                  Apache License 2.0
└── NOTICE                   third-party material and attributions
```

---

## Building and testing

Requirements: Go 1.25 or later.

```
# Build the CRC (Linux and Windows binaries in dist/bin/)
scripts/build-crc.sh            # or scripts\build-crc.bat

# Full verification: go vet, go build, go test -race
scripts/test-all.sh             # or scripts\test-all.bat

# Quarantined conformance tests (known divergences of the CRC from the standard)
scripts/test-conformance-pending.sh    # or .bat
```

### Live test against Portico

Requires a local Portico 3.0 installation and a JDK.

```
# Start the Portico executive; prints the address to use below
start-portico.sh                # or start-portico.bat

# Run the live test against it
VALHALLA_LIVE_PORTICO_ADDR=<address>:<port> scripts/test-live-portico.sh
```

See the header of each script for configuration (`RTI_HOME`, `JAVA_HOME`).

---

## Running the CRC

```
./dist/bin/valhalla-crc -port :52295
```

`-web-port` sets the port of the legacy web gateway and dashboard (default: the main port + 1). There is currently no Valhalla client library, so federates cannot yet use the CRC through the native protocol.

---

## Standards and attribution

The official IEEE files in `docs/` are reprinted with permission from IEEE 1516.1(TM)-2010 and IEEE 1516.2(TM)-2010, as stated in their headers. The texts of the standards are not included in this repository.

---

## Author

Carlos Magno Oliveira de Abreu ([@icemagno](https://github.com/icemagno)) — [magno.mabreu@gmail.com](mailto:magno.mabreu@gmail.com)

## License

Apache License, Version 2.0. See [LICENSE](LICENSE).
