@echo off

set GOPRIVATE=code.asaba.co.id/finpoint/lib,code.asaba.co.id/mc/token
go get code.asaba.co.id/finpoint/lib

go mod vendor
go mod tidy
call build.bat