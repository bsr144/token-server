rem @echo off
set DEBUG_MODE=false
for /f %%A in ('token ip') do set IP_ADDRESS=%%A

rem set IP_ADDRESS=172.26.1.103
rem set IP_ADDRESS=192.168.0.105
set CACHE_ADDRESS=%IP_ADDRESS%:6379
set VAULT_ADDRESS=https://%IP_ADDRESS%:8200
set SECURE_SERVER_ADDRESS=https://%IP_ADDRESS%:5555
