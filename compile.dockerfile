FROM golang:latest

WORKDIR /go/src/app
COPY . .

RUN go install -v ./...
RUN mkdir /token
RUN go build -o /token/token
VOLUME ["/token/bin"]
HEALTHCHECK --interval=5s --timeout=3s \
    CMD curl --insecure -f https://localhost:8443/status || exit 1
RUN chmod u+x ./deploy/sleep.sh
CMD ["./deploy/sleep.sh"]