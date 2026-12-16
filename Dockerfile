FROM golang:1.27-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
RUN go build -trimpath -tags sqlite_omit_load_extension github.com/mattn/go-sqlite3 github.com/dgraph-io/badger/v3 golang.org/x/net/html
COPY . .
RUN go test -trimpath -tags sqlite_omit_load_extension ./... && go build -trimpath -tags sqlite_omit_load_extension -ldflags="-s -w" -o /out/jwstudy . \
    && install -d -m 0700 -o 10001 -g 10001 /out/data

FROM debian:bookworm-slim
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=10001:10001 /out/data /data
COPY --from=build /out/jwstudy /usr/local/bin/jwstudy
ENV JW_DATA_DIR=/data JW_CONTAINER=1
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/jwstudy"]
