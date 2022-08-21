FROM golang:latest

WORKDIR /go/src/app
COPY . .

ARG VERSION
ENV VERSION ${VERSION}

ARG HASH
ENV HASH ${HASH}

ARG BUILD
ENV BUILD ${BUILD}

RUN go install -v ./...
RUN mkdir /token
RUN go build -ldflags="-X 'code.asaba.co.id/finpoint/lib/version.Release=${VERSION}' -X 'code.asaba.co.id/finpoint/lib/version.Hash=${HASH}' -X 'code.asaba.co.id/finpoint/lib/version.Build=${BUILD}'" -o /token/token
VOLUME ["/token/bin"]
HEALTHCHECK --interval=5s --timeout=3s \
    CMD curl --intoken -f https://localhost:8443/status || exit 1
RUN chmod u+x ./deploy/sleep.sh
CMD ["./deploy/sleep.sh"]