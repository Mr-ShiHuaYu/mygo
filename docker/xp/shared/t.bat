@echo off
REM Run one package's tests from the shared source tree and leave the
REM output where the host can read it.
REM   t.bat <dir relative to repo> <test regex>
set SHARE=Z:
if not exist "%SHARE%\repo\" set SHARE=\\host.lan\Data
del /q "%SHARE%\one.log" 2>nul
pushd "%SHARE%\repo\%~1"
if errorlevel 1 (
  echo no such directory: %~1 > "%SHARE%\one.log"
  goto :eof
)
echo args [%~1] [%~2] >> "%SHARE%\one.log"
for %%f in (*.test.exe) do echo running %%f >> "%SHARE%\one.log" & "%%f" -test.v -test.run "%~2" > "%SHARE%\one.log" 2>&1
echo EXIT=%ERRORLEVEL% >> "%SHARE%\one.log"
popd
