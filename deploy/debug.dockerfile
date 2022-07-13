FROM golang:latest

RUN mkdir /token

WORKDIR /go/src/app
COPY ./bin /token
COPY ./sleep.sh /token
ENV PATH=/token:$PATH
VOLUME ["/token/data"]
VOLUME ["/token/config"]
VOLUME ["/token/logs"]
HEALTHCHECK --interval=5s --timeout=3s \
    CMD curl --cert /token/cert/client.crt --key /token/cert/client-key.pem --cacert /token/cert/ca.crt -f https://localhost:8443/ || exit 1
WORKDIR /token
RUN chmod u+x token
CMD ["./sleep.sh"]