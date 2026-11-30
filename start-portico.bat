@echo off
rem Starts the central executive of the reference Portico 3.0.0 (TECHNICAL-MEMORY.md, TM-008 and TM-009).
rem
rem Usage:
rem   start-portico.bat
rem   set RTI_HOME=D:\other\portico & set JAVA_HOME=D:\other\jdk & start-portico.bat
rem
rem Environment variables (optional):
rem   RTI_HOME   Portico installation (default: ..\portico-2.2.0, relative to the folder of this script,
rem              that is, the portico-2.2.0 folder next to this repository in the workspace; the folder
rem              is named 2.2.0 but the version is 3.0.0)
rem   JAVA_HOME  JDK used to run Portico (default: C:\jdk-22)
rem
rem What it does:
rem   - Checks RTI_HOME\lib\portico.jar, RTI_HOME\RTI.rid and JAVA_HOME\bin\java.exe; exits with 2 and a
rem     message when one is missing.
rem   - Reads the tcp-server port from RTI.rid; refuses to start (exit 1) when that port is already
rem     listening (another Portico executive, or valhalla-crc, which also uses port 52295 by default).
rem   - Runs, from RTI_HOME, "%JAVA_HOME%\bin\java" -jar lib\portico.jar rti. This is the command of the
rem     installation's bin\rtiexec.bat, which cannot be used here because it points to jre\, a Linux JRE.
rem   - When the port starts listening, prints VALHALLA_LIVE_PORTICO_ADDR=<address>:<port> for use with
rem     scripts\test-live-portico.bat.
rem   - The executive runs in the foreground; Ctrl+C stops it. The output is Portico's own.
rem This file must stay pure ASCII: cmd.exe misparses multi-byte UTF-8 in batch files.
rem No labels on purpose: with LF line endings (enforced by .gitattributes) cmd.exe may fail to find
rem batch labels ("cannot find the batch label specified"), so this script uses only if/for blocks.

setlocal enabledelayedexpansion
if not defined RTI_HOME for %%I in ("%~dp0..\portico-2.2.0") do set "RTI_HOME=%%~fI"
if not defined JAVA_HOME set "JAVA_HOME=C:\jdk-22"

if not exist "%RTI_HOME%\" (
  echo start-portico: RTI_HOME does not exist: %RTI_HOME% ^(set RTI_HOME to the Portico installation folder^) 1>&2
  exit /b 2
)
if not exist "%RTI_HOME%\lib\portico.jar" (
  echo start-portico: %RTI_HOME%\lib\portico.jar not found ^(does RTI_HOME point to a Portico installation?^) 1>&2
  exit /b 2
)
if not exist "%RTI_HOME%\RTI.rid" (
  echo start-portico: %RTI_HOME%\RTI.rid not found 1>&2
  exit /b 2
)
if not exist "%JAVA_HOME%\bin\java.exe" (
  echo start-portico: %JAVA_HOME%\bin\java.exe not found ^(set JAVA_HOME to a JDK folder^) 1>&2
  exit /b 2
)

rem tcp-server port from RTI.rid, ignoring lines commented with '#'.
set "TCPLINE="
set "PORT="
for /f "usebackq delims=" %%l in (`findstr /R /C:"^[^#]*tcp-server address=" "%RTI_HOME%\RTI.rid"`) do (
  if not defined TCPLINE set "TCPLINE=%%l"
)
if defined TCPLINE (
  set "REST=!TCPLINE:*port=!"
  for /f tokens^=2^ delims^=^" %%p in ("!REST!") do set "PORT=%%p"
)
if not defined PORT (
  echo start-portico: tcp-server port not found in %RTI_HOME%\RTI.rid 1>&2
  exit /b 2
)

set "BUSY="
for /f "tokens=2" %%a in ('netstat -an ^| findstr /C:"LISTENING" ^| findstr /R /C:":%PORT% "') do (
  if not defined BUSY set "BUSY=%%a"
)
if defined BUSY (
  echo start-portico: port %PORT% is already listening at %BUSY% ^(another Portico executive or valhalla-crc?^) 1>&2
  exit /b 1
)

echo start-portico: RTI_HOME=%RTI_HOME%
echo start-portico: JAVA_HOME=%JAVA_HOME%
echo start-portico: starting the executive ^(port %PORT% from RTI.rid^); Ctrl+C stops it.

rem Background helper: waits up to 60 s for the port to listen and prints the address to use.
start "" /b powershell -NoProfile -ExecutionPolicy Bypass -Command "for ($i = 0; $i -lt 60; $i++) { $c = Get-NetTCPConnection -LocalPort %PORT% -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1; if ($c) { $a = [string]$c.LocalAddress + ':%PORT%'; Write-Host ''; Write-Host ('start-portico: executive listening at ' + $a); Write-Host ('start-portico: use  VALHALLA_LIVE_PORTICO_ADDR=' + $a); Write-Host ''; exit 0 }; Start-Sleep -Seconds 1 }; [Console]::Error.WriteLine('start-portico: WARNING: port %PORT% did not start listening within 60 s; see the Portico output.'); exit 1"

pushd "%RTI_HOME%"
"%JAVA_HOME%\bin\java.exe" -jar lib\portico.jar rti
set "RC=!errorlevel!"
popd
echo start-portico: the executive exited ^(code %RC%^).
exit /b %RC%
