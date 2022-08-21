docker stop token-server
docker rm token-server
docker login -u asaba -p yGx_Rwj876z2es3m_cbq registry.asaba.co.id
docker run -d -e DEBUG_MODE -e SECURE_SERVER_ADDRESS -e VAULT_ADDRESS -e CACHE_ADDRESS -v E:\token\config:/token/config -v E:\token\cert:/token/cert -v E:\token\logs:/token/logs -p 8443:8443 --name token-server registry.asaba.co.id/mc/token/token-server:latest
