@echo off
setlocal EnableExtensions
cd /d "%~dp0"
title DocLogista - Build

powershell.exe -NoLogo -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\build.ps1" %*
set EXITCODE=%ERRORLEVEL%

if %EXITCODE% NEQ 0 (
    echo.
    echo [DocLogista] Build failed with exit code %EXITCODE%.
    exit /b %EXITCODE%
)
