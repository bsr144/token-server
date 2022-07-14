docker stop token-server
docker rm token-server
docker run -d -e VAULT_ADDRESS -e CACHE_ADDRESS -v /storage/token/config:/token/config -v /storage/token/cert:/token/cert -v /storage/token/logs:/token/logs -p 8888:8443 --name token-server token-server
cp ./bin/token /storage/token
chmod u+x /storage/token/token