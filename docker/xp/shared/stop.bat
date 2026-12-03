@echo off
taskkill /F /T /IM xp-testrunner.exe
taskkill /F /T /IM ui_editor.test.exe
taskkill /F /T /IM root.test.exe
del /Q "Z:\test-results\*.*"
