docker stop token-server
docker rm token-server
docker run -d -e DEBUG_MODE -e VAULT_ADDRESS -e CACHE_ADDRESS -v E:\token\config:/token/config -v E:\token\cert:/token/cert -v E:\token\logs:/token/logs -p 8443:8443 --name token-server token-server
