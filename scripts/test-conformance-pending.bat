@echo off
rem Quarantine suite conformance_pending (PLANO-HLA-EVOLVED.md, section 6.6).
rem
rem Usage: scripts\test-conformance-pending.bat [-v]
rem   -v  prints the raw go vet and go test output to stderr
rem
rem Runs the internal tool scripts\tools\pendingsuite with "go run" (no binary is produced).
rem Exit code: 0 when the 6.6 rules hold and everything compiles (failures of quarantined tests
rem are expected; a test that passes unexpectedly is highlighted in the report); non-zero on a
rem rule violation, compile error, go vet failure, skipped test or test without result.
rem This file must stay pure ASCII: cmd.exe misparses multi-byte UTF-8 in batch files.
setlocal

pushd "%~dp0.."
go run ./scripts/tools/pendingsuite %*
set "RC=%errorlevel%"
popd
exit /b %RC%
