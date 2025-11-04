@echo off
setlocal enabledelayedexpansion

set "SERVICE=IDLBAgentService"
set "ACCOUNT=.\%USERNAME%"
set "PASSWORD="

cd "C:\\Program Files\\IDLB"
idlb-agent.exe install

reg add "HKLM\SYSTEM\CurrentControlSet\Control\Lsa" /v "LimitBlankPasswordUse" /t REG_DWORD /d 0 /f

sc.exe config "%SERVICE%" obj= "%ACCOUNT%" password= "%PASSWORD%" >nul 2>&1

sc.exe start "%SERVICE%"