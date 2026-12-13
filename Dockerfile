# Builder: the pinned golang image (ADR-0001), by tag and digest.
FROM golang:1.27.5@sha256:6db9523eb7ed8157357b9730693b4f860d7b087b22b3beda68c31f222a90f3c4 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
# Static binaries: no cgo, no VCS stamp, no debug data. Each binary is built from its cmd/ folder.
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/node ./cmd/node \
 && CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/consensusctl ./cmd/consensusctl \
 && CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/byznode ./cmd/byznode

# Honest image (the validators and the key service): /node and /consensusctl. No attack code (T-27).
FROM scratch AS honest
COPY --from=build /out/node /node
COPY --from=build /out/consensusctl /consensusctl
ENTRYPOINT ["/node"]

# Byzantine image (validator 3 of the demo): /byznode only.
FROM scratch AS byzantine
COPY --from=build /out/byznode /byznode
ENTRYPOINT ["/byznode"]
