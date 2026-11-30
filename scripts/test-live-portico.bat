@echo off
rem Live test against a real Portico executive (Sprint 0 decision D5; gates of Sprints 4 and 13).
rem
rem Usage:
rem   set VALHALLA_LIVE_PORTICO_ADDR=host:port
rem   scripts\test-live-portico.bat
rem
rem Runs TestIntegration_LivePortico_* in test\integration with PORTICO_LIVE_TEST=true. Fails when
rem the variable is not set, when the test fails, when it is skipped or when no live test passes:
rem this command never exits 0 unless the live test really ran.
rem
rem Setup (reference Portico 3.0.0, installed in folder portico-2.2.0: TECHNICAL-MEMORY.md, TM-002 and TM-009):
rem   1. Central executive, started from ..\portico-2.2.0 (the portico-2.2.0 folder next to this
rem      repository in the workspace), by ..\portico-2.2.0\start-portico.bat, outside this repository:
rem        "%JAVA_HOME%\bin\java" -jar lib\portico.jar rti
rem      (bin\rtiexec.bat of this installation points to jre\, a Java 11 runtime for Linux that does not
rem      run on Windows; the command above is the rtiexec command with this machine's JDK). Listens on
rem      SITE_LOCAL:52295 (installation RTI.rid). Port 52295 is also the valhalla-crc default: do not
rem      run both at the same time.
rem   2. Federation ExampleFederation: example federate of the Portico installation, from
rem      ..\portico-2.2.0\examples\java\ieee1516e, "windows.bat execute Federate1"
rem      (JAVA_HOME must point to a Windows JDK; java-ieee1516e.jar ships compiled, "windows.bat compile" rebuilds it).
rem      The federate creates the federation, registers the ReadyToRun point and waits for Enter;
rem      do not press Enter before the test finishes.
rem   3. set VALHALLA_LIVE_PORTICO_ADDR=<SITE_LOCAL address of this machine>:52295 and run this script.
rem   4. Afterwards: press Enter in the federate (it finishes and destroys the federation) and stop rtiexec.
rem
rem Exit code: 0 only when the live test ran and passed; 2 without the variable; 1 otherwise.
rem This file must stay pure ASCII: cmd.exe misparses multi-byte UTF-8 in batch files.
setlocal

if "%VALHALLA_LIVE_PORTICO_ADDR%"=="" goto usage

pushd "%~dp0.."
set "PORTICO_LIVE_TEST=true"
set "OUT=%TEMP%\valhalla-live-portico-%RANDOM%%RANDOM%.txt"
go test -race -count=1 -v -run "^TestIntegration_LivePortico_" ./test/integration/ > "%OUT%" 2>&1
set "RC=%errorlevel%"
type "%OUT%"

findstr /L /C:"--- SKIP" "%OUT%" >nul
if not errorlevel 1 goto skipped
findstr /L /C:"--- PASS: TestIntegration_LivePortico_" "%OUT%" >nul
if errorlevel 1 goto nopass

del "%OUT%"
popd
exit /b %RC%

:skipped
echo test-live-portico: FAIL: the live test was skipped. 1>&2
del "%OUT%"
popd
exit /b 1

:nopass
echo test-live-portico: FAIL: no live test passed. 1>&2
del "%OUT%"
popd
if "%RC%"=="0" exit /b 1
exit /b %RC%

:usage
echo test-live-portico: set VALHALLA_LIVE_PORTICO_ADDR=host:port of the Portico executive (see the header of this script). 1>&2
exit /b 2
