@echo off

set GOPRIVATE=codes.asaba.co.id/finpoint/lib,codes.asaba.co.id/mc/token
go get codes.asaba.co.id/finpoint/lib

go mod vendor
go mod tidy
go build