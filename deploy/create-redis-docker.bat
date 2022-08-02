docker stop token-redis

docker rm token-redis
docker run -d -v E:\token\redis\data:/data -v E:\token\redis\conf:/redis/conf -p 6379:6379 --name token-redis redis redis-server /redis/conf/redis.conf
