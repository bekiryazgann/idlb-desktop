@echo off
setlocal ENABLEDELAYEDEXPANSION

echo [1/10] Tray app building
go build -ldflags "-H=windowsgui" -o assets/bin/tray.exe .\cmd\tray\main.go
if errorlevel 1 ( echo Error: tray & exit /b 1 )

echo [2/10] Agent app building
go build -ldflags "-H=windowsgui" -o assets/bin/agent.exe .\cmd\agent\main.go
if errorlevel 1 ( echo Error: tray & exit /b 1 )

echo [3/10] Setup app building
go build -ldflags "-H=windowsgui" -o assets/bin/setup.exe .\cmd\setup\main.go
if errorlevel 1 ( echo Error: tray & exit /b 1 )

echo [4/10] Icon setting
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\agent.exe" --set-icon "C:\Users\DELL\Desktop\idlb-go\assets\icon.ico"
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\tray.exe" --set-icon "C:\Users\DELL\Desktop\idlb-go\assets\icon.ico"
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\setup.exe" --set-icon "C:\Users\DELL\Desktop\idlb-go\assets\icon.ico"

echo [5/10] Agent UAC setting
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\agent.exe" --set-requested-execution-level "requireAdministrator"

echo [6/10] Tray UAC setting
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\tray.exe" --set-requested-execution-level "requireAdministrator"

echo [7/10] Setup UAC setting
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\setup.exe" --set-requested-execution-level "requireAdministrator"

echo [8/10] Agent manifest setting
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\agent.exe" --application-manifest .\app.manifest

echo [9/10] Tray manifest setting
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\tray.exe" --application-manifest .\app.manifest

echo [10/10] Setup manifest setting
.\rcedit-x64.exe "C:\Users\DELL\Desktop\idlb-go\assets\bin\setup.exe" --application-manifest .\app.manifest


xcopy .\assets\bin\setup.exe .\dist\ /s /e /y
explorer .\dist\