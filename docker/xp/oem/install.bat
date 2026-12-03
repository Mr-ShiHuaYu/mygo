@echo off
setlocal enableextensions enabledelayedexpansion

set SHARE=
set RESULT=
set OUT=
set EXITFILE=
set LOGFILE=
set STATUS=FAIL
set EXITCODE=1

echo mygo XP smoke starting > C:\OEM\started.txt

REM Wait for the Samba share from the dockur host.
for /L %%i in (1,1,90) do (
  if exist \\host.lan\Data\ (
    set SHARE=\\host.lan\Data
    goto share_ready
  )
  net use Z: \\host.lan\Data /persistent:no >nul 2>&1
  if exist Z:\ (
    set SHARE=Z:
    goto share_ready
  )
  ping -n 6 127.0.0.1 >nul
)

echo share unavailable > C:\OEM\share-error.txt
goto run_tests

:share_ready
set RESULT=%SHARE%\mygo-result.txt
set OUT=%SHARE%\mygo-smoke.out
set EXITFILE=%SHARE%\mygo-smoke.exit
set LOGFILE=%SHARE%\mygo-guest.log
echo starting > "%RESULT%"

:run_tests
if not exist C:\OEM\mygo-smoke-386.exe (
  echo missing C:\OEM\mygo-smoke-386.exe > C:\OEM\mygo-fail.txt
  set EXITCODE=1
  goto write_result
)

C:\OEM\mygo-smoke-386.exe
set EXITCODE=!ERRORLEVEL!

REM The smoke program writes its own report to the share; normalize here.
set TEXTOK=N
if exist "%SHARE%\mygo-text.txt" (
  findstr /C:"PASS" "%SHARE%\mygo-text.txt" >nul
  if not errorlevel 1 set TEXTOK=Y
)
if "%TEXTOK%"=="N" (
  echo text engine did not report PASS > C:\OEM\mygo-fail.txt
  set STATUS=FAIL
) else (
  if exist "%OUT%" (
    findstr /C:"mygo XP smoke ok" "%OUT%" >nul
    if errorlevel 1 (
      set STATUS=FAIL
    ) else (
      set STATUS=PASS
      set EXITCODE=0
    )
  )
)

:write_result
if not "!SHARE!"=="" (
  echo !STATUS! > "!RESULT!"
  echo !EXITCODE! > "!EXITFILE!"
  echo status=!STATUS! > "!LOGFILE!"
  echo exit=!EXITCODE! >> "!LOGFILE!"
  echo --- guest smoke report --- >> "!LOGFILE!"
  if exist "%OUT%" type "%OUT%" >> "!LOGFILE!"
  if exist C:\OEM\mygo-fail.txt type C:\OEM\mygo-fail.txt >> "!LOGFILE!"
)

REM Boot-time retest hook for cached disks: run shared run.bat on next boot.
if not exist "%USERPROFILE%\Start Menu\Programs\Startup" mkdir "%USERPROFILE%\Start Menu\Programs\Startup"
echo @echo off > "%USERPROFILE%\Start Menu\Programs\Startup\mygo-retest.bat"
echo if exist \\host.lan\Data\run.bat call \\host.lan\Data\run.bat >> "%USERPROFILE%\Start Menu\Programs\Startup\mygo-retest.bat"
echo if exist Z:\run.bat call Z:\run.bat >> "%USERPROFILE%\Start Menu\Programs\Startup\mygo-retest.bat"

REM No shutdown here: the host drives the run, and a reboot would start the
REM whole suite again on the next boot.

endlocal
