@echo off

cd /d "%~dp0\.."

set "REF_NAME=dev (undefined)"
for /f "delims=" %%i in ('git branch --show-current 2^>nul') do set "REF_NAME=%%i"
if not defined REF_NAME (
    for /f "delims=" %%i in ('git describe --tags --exact-match 2^>nul') do set "REF_NAME=%%i"
)
go run github.com/tc-hib/go-winres@v0.3.3 make --arch amd64 --out rsrc --file-version "%REF_NAME%" --product-version "%REF_NAME%"
cp rsrc_windows_amd64.syso cmd\cli
cp rsrc_windows_amd64.syso cmd\service
set INFO=github.com/SilentBless/stalzone-tunnel-switcher/internal/buildinfo
for /f "delims=" %%i in ('git rev-parse --short^=7 HEAD 2^>nul') do set LDFLAGS=-s -w -X %INFO%.Version=%REF_NAME% -X %INFO%.Commit=%%i
go build -trimpath -ldflags="%LDFLAGS%" -o cli.exe .\cmd\cli
go build -trimpath -ldflags="%LDFLAGS% -H=windowsgui" -o service.exe .\cmd\service
