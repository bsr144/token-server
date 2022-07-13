go build

docker stop token-compile
docker rm token-compile
docker rmi tokencmp

docker build -t tokencmp -f compile.dockerfile .
docker run -d --name token-compile tokencmp
docker cp token-compile:/token/token ./deploy/bin
docker stop token-compile
docker rm token-compile
docker rmi tokencmp

copy token.exe .\deploy
copy .\config\* .\deploy\config
copy .\config\client\* .\deploy\config\client
copy .\config\server\* .\deploy\config\server

copy-cert.bat

