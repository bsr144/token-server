call build.bat

docker stop token-compile
docker rm token-compile
docker rmi tokencmp

docker build --progress plain --build-arg VERSION=%VERSION% --build-arg HASH=%HASH% --build-arg BUILD=%BUILD% -t tokencmp -f compile.dockerfile .
docker run -e VERSION -e HASH -e BUILD -d --name token-compile tokencmp

docker cp token-compile:/token/token ./deploy/bin
docker stop token-compile
docker rm token-compile
docker rmi tokencmp

copy token.exe .\deploy
copy .\config\* .\deploy\config
copy .\config\client\* .\deploy\config\client
copy .\config\server\* .\deploy\config\server

rem call copy-cert.bat

