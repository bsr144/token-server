docker stop token-server
docker rm token-server
docker rmi token-server

docker build -t token-server -f debug.dockerfile .
