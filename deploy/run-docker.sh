docker stop tokenserver
docker rm tokenserver
docker run -d -e VAULT_ADDRESS -e CACHE_ADDRESS -v /storage/token/config:/token/config -v /storage/token/cert:/token/cert -v /storage/token/logs:/token/logs -p 8888:8443 --name tokenserver tokenserver
cp ./bin/token /storage/token
chmod u+x /storage/token/token