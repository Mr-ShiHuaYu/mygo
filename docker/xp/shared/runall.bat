@echo off
REM Go finds the IANA zones in zoneinfo.zip: Windows keeps only its own
REM names in the registry, and XP has no Go toolchain to borrow one from.
if exist "Z:\zoneinfo.zip" set ZONEINFO=Z:\zoneinfo.zip
if not exist "Z:\test-results" mkdir "Z:\test-results"
Z:\repo\xp-testrunner.exe Z:\repo Z:\test-results
