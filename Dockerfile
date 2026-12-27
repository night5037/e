FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download github.com/coder/websocket
COPY cmd/rageserver/ cmd/rageserver/
COPY internal/ internal/
RUN mkdir -m 0700 /data && touch /data/.writer && \
    CGO_ENABLED=0 GOPROXY=off go build -trimpath -buildvcs=false -o /rageserver ./cmd/rageserver

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /rageserver /rageserver
COPY --from=build --chown=10001:10001 /data /data
USER 10001:10001
ENTRYPOINT ["/rageserver"]
