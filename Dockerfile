# Pinned by digest so a rerun of the same commit cannot change what the commit tag points at.
FROM golang:1.26-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab AS builder
RUN apk update && apk add --no-cache git
WORKDIR $GOPATH/src/istio-config-validator/
COPY . .
RUN CGO_ENABLED=0 go build -a -ldflags '-extldflags "-static"' -o /go/bin/istio-config-validator ./cmd/istio-config-validator/

FROM busybox@sha256:a46257e06c82ad85242d0d38077d0a52d9896389ca60a1a59d3463db586e5fa4
COPY --from=builder /go/bin/istio-config-validator /go/bin/istio-config-validator

ENTRYPOINT ["/go/bin/istio-config-validator"]
