@echo on
for /f %%A in ('token version --release-only=true') do set VERSION=%%A

docker stop token-server
docker rm token-server:latest
docker rmi registry.asaba.co.id/mc/token/token-server:latest

docker login -u asaba -p yGx_Rwj876z2es3m_cbq registry.asaba.co.id
docker build -t registry.asaba.co.id/mc/token/token-server:latest -t registry.asaba.co.id/mc/token/token-server:%VERSION% .

docker push registry.asaba.co.id/mc/token/token-server:latest
docker push registry.asaba.co.id/mc/token/token-server:%VERSION%

docker rmi registry.asaba.co.id/mc/token/token-server:%VERSION%
