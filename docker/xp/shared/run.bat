@echo off
setlocal enableextensions enabledelayedexpansion

REM Runs on the cached XP disk at every boot (Startup hook set by install.bat).
REM 1) re-run the smoke program so the host can grab a fresh screenshot,
REM 2) run every test binary from the shared folder, writing a PASS/FAIL
REM    summary and a progress heartbeat the host polls.

set SHARE=\\host.lan\Data
if not exist "%SHARE%\" (
  if exist Z:\ set SHARE=Z:
)
if not exist "%SHARE%\" goto done

set RESULT=%SHARE%\mygo-result.txt
set OUT=%SHARE%\mygo-smoke.out
set EXITFILE=%SHARE%\mygo-smoke.exit
set LOGFILE=%SHARE%\mygo-guest.log
set TESTRES=%SHARE%\test-results

echo starting > "%RESULT%"
echo. > "%OUT%"
echo. > "%LOGFILE%"
if exist "%TESTRES%" rmdir /S /Q "%TESTRES%" >nul 2>&1
mkdir "%TESTRES%" >nul 2>&1

REM ---- 1. smoke (window shows 15s for the host screenshot) ----
if not exist "%SHARE%\mygo-smoke-386.exe" (
  echo missing mygo-smoke-386.exe >> "%LOGFILE%"
) else (
  echo smoke starting %TIME% >> "%LOGFILE%"
  "%SHARE%\mygo-smoke-386.exe"
  echo smoke-exit=!ERRORLEVEL! >> "%LOGFILE%"
)

set TEXTOK=N
if exist "%SHARE%\mygo-text.txt" (
  findstr /C:"PASS" "%SHARE%\mygo-text.txt" >nul
  if not errorlevel 1 set TEXTOK=Y
)
if "%TEXTOK%"=="N" (
  echo FAIL > "%RESULT%"
) else (
  if exist "%OUT%" (
    findstr /C:"mygo XP smoke ok" "%OUT%" >nul
    if errorlevel 1 ( echo FAIL > "%RESULT%" ) else ( echo PASS > "%RESULT%" )
  ) else (
    echo FAIL > "%RESULT%"
  )
)
echo result=!TEXTOK! >> "%LOGFILE%"

REM A finished run leaves tests-done.txt: a later boot shows the window
REM again but does not re-run the suite, which the host asks for by
REM deleting the file.
if exist "%SHARE%\tests-done.txt" (
  echo suite already run, smoke only >> "%LOGFILE%"
  goto done
)

REM ---- 2. the full test suite ----
REM The binaries live inside a full copy of the source tree, one per
REM package directory: a test binary does not cd to its package the way
REM `go test` does, and many tests open testdata/ or ../../ relative to it.
if not exist "%SHARE%\repo\xp-testrunner.exe" (
  echo test-runner missing, skipping tests >> "%LOGFILE%"
  goto done
)

REM Go resolves IANA zone names from zoneinfo.zip: XP's registry has only
REM the Windows names, so without it time.LoadLocation("Asia/Tokyo") fails.
if exist "%SHARE%\zoneinfo.zip" set ZONEINFO=%SHARE%\zoneinfo.zip

echo tests starting %TIME% >> "%LOGFILE%"
"%SHARE%\repo\xp-testrunner.exe" "%SHARE%\repo" "%TESTRES%" >> "%LOGFILE%" 2>&1
echo testrunner-exit=!ERRORLEVEL! %TIME% >> "%LOGFILE%"
echo done > "%SHARE%\tests-done.txt"

:done
endlocal
