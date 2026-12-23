@echo off
title INDUSTRIX AI
cd /d "%~dp0"
echo ==================================================
echo   INDUSTRIX AI - Industrial Digital Twin Platform
echo ==================================================
if exist "INDUSTRIX-AI.exe" (
  echo Starting INDUSTRIX AI... your browser will open automatically.
  echo Keep this window open while using the app. Press Ctrl+C to stop.
  "INDUSTRIX-AI.exe"
) else (
  echo INDUSTRIX-AI.exe not found. Building it automatically...
  echo This installs Go if needed, builds the exe, then starts the app.
  powershell -ExecutionPolicy Bypass -File "scripts\build_exe.ps1"
  if exist "INDUSTRIX-AI.exe" (
    "INDUSTRIX-AI.exe"
  ) else (
    echo Build failed. Please read README.md - Troubleshooting.
    pause
  )
)
pause
