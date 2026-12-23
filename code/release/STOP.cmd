@echo off
cd /d "%~dp0"
powershell.exe -NoProfile -ExecutionPolicy Bypass -File ".\launch.ps1" stop
if errorlevel 1 pause
