# Builder: the pinned golang image (ADR-0001), by tag and digest.
FROM golang:1.27.5@sha256:6db9523eb7ed8157357b9730693b4f860d7b087b22b3beda68c31f222a90f3c4 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
# A static binary: no cgo, no VCS stamp, no debug data.
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/node ./cmd/node

# Runtime: nothing but the binary.
FROM scratch
COPY --from=build /out/node /node
ENTRYPOINT ["/node"]
