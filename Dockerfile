ARG GO_VER=1.24
FROM --platform=$BUILDPLATFORM golang:${GO_VER}-alpine AS builder
ARG TARGETOS
ARG TARGETARCH

WORKDIR /go/src/app

COPY go.* ./
RUN go mod download

COPY internal internal
COPY *.go ./

ARG GOCACHE=/go/.build-cache
RUN --mount=type=cache,target=$GOCACHE CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -v -a -o sentinel-archive-api .


FROM arigaio/atlas:0.36.0-alpine AS atlas
FROM alpine:3.20.6

COPY --from=atlas /atlas /usr/bin/
COPY migrations migrations
COPY --from=builder /go/src/app/sentinel-archive-api ./sentinel-archive-api

CMD ["sh", "-c", "migrations/apply.sh && exec ./sentinel-archive-api"]
