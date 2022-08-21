@echo off

del *.exe

go mod vendor
go mod tidy
go build

@echo off
set DEBUG_MODE=false
for /f %%A in ('token version -release-only=true') do set VERSION=%%A
for /f %%A in ('token version -hash-only=true') do set HASH=%%A
for /f %%A in ('token version -build-only=true') do set BUILD=%%A

echo Building Version: %VERSION% b%BUILD%(%HASH%)
go build -ldflags="-X 'code.asaba.co.id/finpoint/lib/version.Release=%VERSION%' -X 'code.asaba.co.id/finpoint/lib/version.Hash=%HASH%' -X 'code.asaba.co.id/finpoint/lib/version.Build=%BUILD%'" token.go
echo Build finished.
