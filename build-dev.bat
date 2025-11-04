@echo off
setlocal ENABLEDELAYEDEXPANSION

echo [1/4] Tray app building
go build -o assets/bin/tray.exe .\cmd\tray\main.go
if errorlevel 1 ( echo Error: tray & exit /b 1 )

echo [2/4] Agent app building
go build -o assets/bin/agent.exe .\cmd\agent\main.go
if errorlevel 1 ( echo Error: tray & exit /b 1 )

echo [3/4] Setup app building
go build -o assets/bin/setup-dev.exe .\cmd\setup\main.go
if errorlevel 1 ( echo Error: tray & exit /b 1 )

echo [4/4] Icon setting
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\agent.exe" --set-icon "C:\Users\DELL\Desktop\idlb-go\assets\icon.ico"
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\tray.exe" --set-icon "C:\Users\DELL\Desktop\idlb-go\assets\icon.ico"
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\setup.exe" --set-icon "C:\Users\DELL\Desktop\idlb-go\assets\icon.ico"


