docker run -d --name=postgresdb --restart always -e POSTGRES_PASSWORD=password.1 -e PGDATA=/data -v E:\database\docker\postgres\data:/data -p 5432:5432 postgres:latest

docker run -d --name=postgresdb2 --restart always -e POSTGRES_PASSWORD=password.1 -e PGDATA=/data -v E:\database\docker\postgres\data2:/data -p 5433:5432 postgres:latest