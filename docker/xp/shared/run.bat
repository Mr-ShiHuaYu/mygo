@echo off
setlocal enableextensions enabledelayedexpansion

set SHARE=\\host.lan\Data
set STATUS=FAIL
set EXITCODE=1
if not exist "%SHARE%" (
  if exist Z:\ set SHARE=Z:
)
if not exist "%SHARE%" goto done

echo starting > "%SHARE%\mygo-result.txt"
echo. > "%SHARE%\mygo-smoke.out"

if not exist "%SHARE%\mygo-smoke-386.exe" (
  echo missing mygo-smoke-386.exe > "%SHARE%\mygo-smoke.out"
  echo FAIL > "%SHARE%\mygo-result.txt"
  echo 1 > "%SHARE%\mygo-smoke.exit"
  goto done
)

"%SHARE%\mygo-smoke-386.exe"
set EXITCODE=!ERRORLEVEL!
echo exit=!EXITCODE! > "%SHARE%\mygo-smoke.exit"

set TEXTOK=N
if exist "%SHARE%\mygo-text.txt" (
  findstr /C:"PASS" "%SHARE%\mygo-text.txt" >nul
  if not errorlevel 1 set TEXTOK=Y
)
if "%TEXTOK%"=="N" (
  echo FAIL > "%SHARE%\mygo-result.txt"
) else (
  if exist "%SHARE%\mygo-smoke.out" (
    findstr /C:"mygo XP smoke ok" "%SHARE%\mygo-smoke.out" >nul
    if errorlevel 1 (
      echo FAIL > "%SHARE%\mygo-result.txt"
    ) else (
      echo PASS > "%SHARE%\mygo-result.txt"
      set EXITCODE=0
    )
  ) else (
    echo FAIL > "%SHARE%\mygo-result.txt"
  )
)

:done
endlocal
